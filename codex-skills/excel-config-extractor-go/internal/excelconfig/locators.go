package excelconfig

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/xuri/excelize/v2"
)

type textCell struct {
	Cell  Cell
	Label string
}

type resolvedTable struct {
	Columns       map[string]int
	ColumnLetters map[string]string
	Rows          []int
	Driver        string
}

type tableData struct {
	Rows    []int
	Columns map[string][]Value
}

func textCellIndex(cells []Cell) []textCell {
	result := make([]textCell, 0)
	for _, cell := range cells {
		if cell.Character == nil || cell.IsBlank() {
			continue
		}
		result = append(result, textCell{
			Cell:  cell,
			Label: strings.TrimSpace(*cell.Character),
		})
	}
	return result
}

func resolveFieldLocator(
	textCells []textCell,
	allCells []Cell,
	locator FieldLocator,
	filePath string,
) (Value, bool, error) {
	switch locator.Kind {
	case "label_value":
		labels := locator.Labels
		if len(labels) == 0 && locator.Label != "" {
			labels = FlexStrings{locator.Label}
		}
		if len(labels) == 0 {
			return NullValue(), false, fmt.Errorf("label_value 需要 label 或 labels")
		}
		for _, label := range labels {
			pattern, err := regexp.Compile(regexp.QuoteMeta(label) + `\s*[：:]\s*(.*)$`)
			if err != nil {
				return NullValue(), false, fmt.Errorf("compile label locator %q: %w", label, err)
			}
			for _, cell := range textCells {
				match := pattern.FindStringSubmatch(cell.Label)
				if len(match) > 1 {
					return TextValue(normalizeText(match[1])), true, nil
				}
			}
		}
		return NullValue(), false, nil
	case "regex_match":
		if locator.Pattern == "" {
			return NullValue(), false, fmt.Errorf("regex_match 需要 pattern")
		}
		pattern, err := regexp.Compile(locator.Pattern)
		if err != nil {
			return NullValue(), false, fmt.Errorf("compile regex_match %q: %w", locator.Pattern, err)
		}
		for _, cell := range textCells {
			match := pattern.FindStringSubmatch(cell.Label)
			if match == nil {
				continue
			}
			if locator.Group > 0 && len(match) > locator.Group {
				return TextValue(match[locator.Group]), true, nil
			}
			return TextValue(match[0]), true, nil
		}
		return NullValue(), false, nil
	case "text_contains":
		values := locator.Values
		if len(values) == 0 && locator.Value != "" {
			values = FlexStrings{locator.Value}
		}
		for _, cell := range textCells {
			for _, value := range values {
				if strings.Contains(cell.Label, value) {
					return TextValue(cell.Label), true, nil
				}
			}
		}
		return NullValue(), false, nil
	case "fixed_cell":
		if locator.Address == "" {
			return NullValue(), false, fmt.Errorf("fixed_cell 需要 address")
		}
		address := strings.ToUpper(strings.TrimSpace(locator.Address))
		for _, cell := range allCells {
			if strings.ToUpper(cell.Address) != address {
				continue
			}
			switch {
			case cell.Character != nil:
				return TextValue(*cell.Character), true, nil
			case cell.Numeric != nil:
				return NumberValue(*cell.Numeric), true, nil
			default:
				return NullValue(), true, nil
			}
		}
		return NullValue(), false, nil
	case "file_name_stem":
		if filePath == "" {
			return NullValue(), false, fmt.Errorf("file_name_stem 缺少文件路径")
		}
		base := filepath.Base(filePath)
		extension := filepath.Ext(base)
		return TextValue(strings.TrimSuffix(base, extension)), true, nil
	default:
		return NullValue(), false, fmt.Errorf("不支持的字段时间定位类型：%s", locator.Kind)
	}
}

func normalizeFieldValue(value Value, field FieldConfig) Value {
	if !field.Normalize.RemoveWhitespace || value.kind != ValueText {
		return value
	}
	return TextValue(strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return -1
		}
		return character
	}, value.text))
}

func normalizeText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func resolveAnchor(textCells []textCell, anchor AnchorConfig) (*textCell, error) {
	occurrence := defaultValue(anchor.Occurrence, "first")
	hits := make([]textCell, 0)
	switch anchor.Kind {
	case "text_contains":
		values := anchor.Values
		if len(values) == 0 && anchor.Value != "" {
			values = FlexStrings{anchor.Value}
		}
		for _, cell := range textCells {
			for _, value := range values {
				if strings.Contains(cell.Label, value) {
					hits = append(hits, cell)
					break
				}
			}
		}
	case "text_equals":
		values := anchor.Values
		if len(values) == 0 && anchor.Value != "" {
			values = FlexStrings{anchor.Value}
		}
		allowed := make(map[string]bool, len(values))
		for _, value := range values {
			allowed[value] = true
		}
		for _, cell := range textCells {
			if allowed[cell.Label] {
				hits = append(hits, cell)
			}
		}
	case "regex":
		pattern, err := regexp.Compile(anchor.Pattern)
		if err != nil {
			return nil, fmt.Errorf("compile anchor regex %q: %w", anchor.Pattern, err)
		}
		for _, cell := range textCells {
			if pattern.MatchString(cell.Label) {
				hits = append(hits, cell)
			}
		}
	default:
		return nil, fmt.Errorf("不支持的 anchor 类型：%s", anchor.Kind)
	}
	if len(hits) == 0 {
		return nil, nil
	}
	sort.SliceStable(hits, func(left, right int) bool {
		if hits[left].Cell.Row != hits[right].Cell.Row {
			return hits[left].Cell.Row < hits[right].Cell.Row
		}
		return hits[left].Cell.Col < hits[right].Cell.Col
	})
	if occurrence == "last" {
		hit := hits[len(hits)-1]
		return &hit, nil
	}
	hit := hits[0]
	return &hit, nil
}

func resolveHeaderColumn(
	textCells []textCell,
	column ColumnConfig,
	maxRow int,
) (int, error) {
	value := column.Text
	if value == "" && len(column.Values) > 0 {
		value = column.Values[0]
	}
	if value == "" {
		return 0, fmt.Errorf("header 列定位需要 text")
	}
	counts := make(map[int]int)
	for _, cell := range textCells {
		if maxRow > 0 && cell.Cell.Row >= maxRow {
			continue
		}
		var matches bool
		switch defaultValue(column.Match, "exact") {
		case "exact":
			matches = cell.Label == value
		case "contains":
			matches = strings.Contains(cell.Label, value)
		case "regex":
			pattern, err := regexp.Compile(value)
			if err != nil {
				return 0, fmt.Errorf("compile header regex %q: %w", value, err)
			}
			matches = pattern.MatchString(cell.Label)
		default:
			return 0, fmt.Errorf("header.match 必须是 exact、contains 或 regex")
		}
		if matches {
			counts[cell.Cell.Col]++
		}
	}
	if len(counts) == 0 {
		return 0, fmt.Errorf("未找到表头列：%s", value)
	}
	columns := make([]int, 0, len(counts))
	for col := range counts {
		columns = append(columns, col)
	}
	sort.Slice(columns, func(left, right int) bool {
		if counts[columns[left]] != counts[columns[right]] {
			return counts[columns[left]] > counts[columns[right]]
		}
		return columns[left] < columns[right]
	})
	return columns[0], nil
}

func numericRelativeColumn(
	cells []Cell,
	driverRows []int,
	relativeCol int,
	direction string,
	coverage string,
	choose string,
) (int, error) {
	driverSet := make(map[int]bool, len(driverRows))
	for _, row := range driverRows {
		driverSet[row] = true
	}
	rowCounts := make(map[int]map[int]bool)
	for _, cell := range cells {
		if !driverSet[cell.Row] || cell.DataType != "numeric" || cell.Numeric == nil {
			continue
		}
		if direction == "left" && cell.Col >= relativeCol {
			continue
		}
		if direction == "right" && cell.Col <= relativeCol {
			continue
		}
		if rowCounts[cell.Col] == nil {
			rowCounts[cell.Col] = make(map[int]bool)
		}
		rowCounts[cell.Col][cell.Row] = true
	}
	columns := make([]int, 0)
	for col, rows := range rowCounts {
		if coverage == "all" {
			if len(rows) == len(driverRows) {
				columns = append(columns, col)
			}
		} else if len(rows) > 0 {
			columns = append(columns, col)
		}
	}
	if len(columns) == 0 {
		return 0, fmt.Errorf(
			"未找到得分行 %s 侧的数字列；coverage=%s",
			direction,
			coverage,
		)
	}
	sort.Ints(columns)
	if choose == "leftmost" {
		return columns[0], nil
	}
	return columns[len(columns)-1], nil
}

func resolveTableColumns(
	cells []Cell,
	textCells []textCell,
	table TableConfig,
	beforeRow int,
) (*resolvedTable, error) {
	resolved := &resolvedTable{
		Columns:       make(map[string]int),
		ColumnLetters: make(map[string]string),
		Driver:        table.Driver,
	}
	columnLetter := func(col int) string {
		name, err := excelize.ColumnNumberToName(col)
		if err != nil {
			return ""
		}
		return name
	}
	for _, columnName := range table.Columns.Keys {
		column := table.Columns.Values[columnName]
		switch column.Kind {
		case "header":
			maxRow := beforeRow
			if maxRow <= 0 {
				maxRow = int(^uint(0) >> 1)
			}
			col, err := resolveHeaderColumn(textCells, column, maxRow)
			if err != nil {
				return nil, err
			}
			resolved.Columns[columnName] = col
			resolved.ColumnLetters[columnName] = columnLetter(col)
		case "fixed_column":
			if column.Column < 1 {
				return nil, fmt.Errorf(
					"tables.columns.%s.column 必须是一基列号",
					columnName,
				)
			}
			resolved.Columns[columnName] = column.Column
			resolved.ColumnLetters[columnName] = columnLetter(column.Column)
		}
	}
	driverCol, ok := resolved.Columns[table.Driver]
	if !ok {
		return nil, fmt.Errorf(
			"driver 列必须先通过 header 或 fixed_column 定位：%s",
			table.Driver,
		)
	}
	rows := make([]int, 0)
	for _, cell := range cells {
		if cell.Col != driverCol || cell.DataType != "numeric" || cell.Numeric == nil {
			continue
		}
		if beforeRow > 0 && cell.Row >= beforeRow {
			continue
		}
		rows = append(rows, cell.Row)
	}
	rows = uniqueSortedInts(rows)
	if len(rows) == 0 {
		return nil, fmt.Errorf("driver 列中没有找到有效数字行")
	}

	remaining := make([]string, 0)
	for _, columnName := range table.Columns.Keys {
		if _, ok := resolved.Columns[columnName]; !ok {
			remaining = append(remaining, columnName)
		}
	}
	for len(remaining) > 0 {
		progressed := false
		nextRemaining := make([]string, 0)
		for _, columnName := range remaining {
			column := table.Columns.Values[columnName]
			if column.Kind != "numeric_left_of" && column.Kind != "numeric_right_of" {
				nextRemaining = append(nextRemaining, columnName)
				continue
			}
			relativeCol, ok := resolved.Columns[column.RelativeTo]
			if !ok {
				nextRemaining = append(nextRemaining, columnName)
				continue
			}
			direction := "right"
			if column.Kind == "numeric_left_of" {
				direction = "left"
			}
			col, err := numericRelativeColumn(
				cells,
				rows,
				relativeCol,
				direction,
				defaultValue(column.Coverage, "any"),
				defaultValue(column.Choose, "rightmost"),
			)
			if err != nil {
				return nil, err
			}
			resolved.Columns[columnName] = col
			resolved.ColumnLetters[columnName] = columnLetter(col)
			progressed = true
		}
		if !progressed {
			return nil, fmt.Errorf("无法解析表列依赖：%s", strings.Join(nextRemaining, ", "))
		}
		remaining = nextRemaining
	}
	resolved.Rows = rows
	return resolved, nil
}

func buildTableData(
	cells []Cell,
	table TableConfig,
	resolved *resolvedTable,
	rows []int,
) *tableData {
	result := &tableData{
		Rows:    append([]int{}, rows...),
		Columns: make(map[string][]Value, table.Columns.Len()),
	}
	rowSet := make(map[int]bool, len(rows))
	for _, row := range rows {
		rowSet[row] = true
	}
	for _, columnName := range table.Columns.Keys {
		column := table.Columns.Values[columnName]
		columnNumber := resolved.Columns[columnName]
		valueType := defaultValue(column.ValueType, "numeric")
		byRow := make(map[int]Value)
		for _, cell := range cells {
			if cell.Col != columnNumber || !rowSet[cell.Row] {
				continue
			}
			if valueType == "text" {
				if cell.Character != nil {
					if _, exists := byRow[cell.Row]; !exists {
						byRow[cell.Row] = TextValue(*cell.Character)
					}
				}
				continue
			}
			if cell.DataType == "numeric" && cell.Numeric != nil {
				if _, exists := byRow[cell.Row]; !exists {
					byRow[cell.Row] = NumberValue(*cell.Numeric)
				}
			}
		}
		values := make([]Value, len(rows))
		for index, row := range rows {
			if value, ok := byRow[row]; ok {
				values[index] = value
			} else {
				values[index] = NullValue()
			}
		}
		if column.FillDown {
			last := NullValue()
			for index := range values {
				if !values[index].IsNull() {
					last = values[index]
				} else if !last.IsNull() {
					values[index] = last
				}
			}
		}
		result.Columns[columnName] = values
	}
	return result
}

func uniqueSortedInts(values []int) []int {
	if len(values) == 0 {
		return []int{}
	}
	sort.Ints(values)
	result := values[:0]
	for _, value := range values {
		if len(result) == 0 || result[len(result)-1] != value {
			result = append(result, value)
		}
	}
	return result
}
