package excelconfig

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Cell is the normalized representation of one worksheet cell.
type Cell struct {
	Sheet     string
	Address   string
	Row       int
	Col       int
	Character *string
	Numeric   *float64
	Logical   *bool
	Date      *string
	DataType  string
	Formula   string
	Content   string
}

// IsBlank reports whether the cell has no value or formula.
func (c Cell) IsBlank() bool {
	return c.DataType == "blank"
}

// FieldValue converts a cell into an extraction value.
func (c Cell) FieldValue() Value {
	switch {
	case c.Character != nil:
		return TextValue(*c.Character)
	case c.Numeric != nil:
		return NumberValue(*c.Numeric)
	case c.Logical != nil:
		return BoolValue(*c.Logical)
	case c.Date != nil:
		return TextValue(*c.Date)
	default:
		return NullValue()
	}
}

// ReadWorkbook reads non-empty cells from one worksheet.
func ReadWorkbook(path string, selector SheetSelector) ([]Cell, error) {
	file, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open workbook %q: %w", path, err)
	}
	cells, readErr := readWorkbookCells(file, selector)
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close workbook %q: %w", path, closeErr)
	}
	return cells, nil
}

func readWorkbookCells(file *excelize.File, selector SheetSelector) ([]Cell, error) {
	sheet, err := resolveSheetName(file, selector)
	if err != nil {
		return nil, err
	}
	rawRows, err := file.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("read worksheet %q: %w", sheet, err)
	}
	mergedNonOrigin, err := mergedNonOriginCells(file, sheet)
	if err != nil {
		return nil, err
	}
	dateStyleCache := make(map[int]bool)
	cells := make([]Cell, 0)
	for rowIndex, rawRow := range rawRows {
		rowNumber := rowIndex + 1
		for colIndex, rawValue := range rawRow {
			colNumber := colIndex + 1
			if mergedNonOrigin[[2]int{rowNumber, colNumber}] {
				continue
			}
			address, err := excelize.CoordinatesToCellName(colNumber, rowNumber)
			if err != nil {
				return nil, fmt.Errorf("format cell coordinate (%d,%d): %w", rowNumber, colNumber, err)
			}
			cell, include, err := readCell(
				file,
				sheet,
				address,
				rowNumber,
				colNumber,
				rawValue,
				dateStyleCache,
			)
			if err != nil {
				return nil, err
			}
			if include {
				cells = append(cells, cell)
			}
		}
	}
	sort.SliceStable(cells, func(left, right int) bool {
		if cells[left].Row != cells[right].Row {
			return cells[left].Row < cells[right].Row
		}
		return cells[left].Col < cells[right].Col
	})
	return cells, nil
}

func mergedNonOriginCells(file *excelize.File, sheet string) (map[[2]int]bool, error) {
	merged, err := file.GetMergeCells(sheet, true)
	if err != nil {
		return nil, fmt.Errorf("read merged cells for %q: %w", sheet, err)
	}
	result := make(map[[2]int]bool)
	for _, merge := range merged {
		if len(merge) == 0 {
			continue
		}
		parts := strings.Split(merge[0], ":")
		if len(parts) != 2 {
			continue
		}
		startCol, startRow, startErr := excelize.CellNameToCoordinates(parts[0])
		endCol, endRow, endErr := excelize.CellNameToCoordinates(parts[1])
		if startErr != nil || endErr != nil {
			continue
		}
		for row := startRow; row <= endRow; row++ {
			for col := startCol; col <= endCol; col++ {
				if row == startRow && col == startCol {
					continue
				}
				result[[2]int{row, col}] = true
			}
		}
	}
	return result, nil
}

func resolveSheetName(file *excelize.File, selector SheetSelector) (string, error) {
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return "", fmt.Errorf("workbook has no worksheets")
	}
	if selector.Name != "" {
		for _, sheet := range sheets {
			if sheet == selector.Name {
				return sheet, nil
			}
		}
		for _, sheet := range sheets {
			if strings.EqualFold(sheet, selector.Name) {
				return sheet, nil
			}
		}
		return "", fmt.Errorf("worksheet %q does not exist", selector.Name)
	}
	index := selector.Index
	if index == 0 {
		index = 1
	}
	if index < 1 || index > len(sheets) {
		return "", fmt.Errorf("sheet index %d is outside 1..%d", index, len(sheets))
	}
	return sheets[index-1], nil
}

func readCell(
	file *excelize.File,
	sheet string,
	address string,
	row int,
	col int,
	rawValue string,
	dateStyles map[int]bool,
) (Cell, bool, error) {
	cellType, err := file.GetCellType(sheet, address)
	if err != nil {
		return Cell{}, false, fmt.Errorf("read cell type %s!%s: %w", sheet, address, err)
	}
	formula, err := file.GetCellFormula(sheet, address)
	if err != nil {
		return Cell{}, false, fmt.Errorf("read cell formula %s!%s: %w", sheet, address, err)
	}
	formattedValue, err := file.GetCellValue(sheet, address)
	if err != nil {
		return Cell{}, false, fmt.Errorf("read formatted cell %s!%s: %w", sheet, address, err)
	}
	if rawValue == "" && formattedValue == "" && formula == "" && cellType == excelize.CellTypeUnset {
		return Cell{}, false, nil
	}

	cell := Cell{
		Sheet:    sheet,
		Address:  address,
		Row:      row,
		Col:      col,
		DataType: "blank",
		Formula:  formula,
		Content:  firstNonEmpty(rawValue, formattedValue),
	}

	switch cellType {
	case excelize.CellTypeBool:
		value, ok := parseBool(rawValue, formattedValue)
		if ok {
			cell.Logical = &value
			cell.DataType = "logical"
			cell.Content = boolText(value)
		}
	case excelize.CellTypeDate:
		value := firstNonEmpty(formattedValue, rawValue)
		cell.Date = &value
		cell.DataType = "date"
		cell.Content = value
	case excelize.CellTypeSharedString, excelize.CellTypeInlineString:
		value := firstNonEmpty(rawValue, formattedValue)
		cell.Character = &value
		cell.DataType = "character"
		cell.Content = value
	case excelize.CellTypeFormula:
		value := firstNonEmpty(rawValue, formattedValue)
		if value == "" {
			return cell, true, nil
		}
		cell.Character = &value
		cell.DataType = "character"
		cell.Content = value
	case excelize.CellTypeError:
		value := firstNonEmpty(formattedValue, rawValue)
		cell.Character = &value
		cell.DataType = "error"
		cell.Content = value
	case excelize.CellTypeNumber, excelize.CellTypeUnset:
		if formula == "" && rawValue == "" && formattedValue == "" {
			return cell, true, nil
		}
		numericText := firstNonEmpty(rawValue, formattedValue)
		if numericText == "" {
			return cell, true, nil
		}
		if isDateStyle(file, sheet, address, dateStyles) {
			value := firstNonEmpty(formattedValue, rawValue)
			cell.Date = &value
			cell.DataType = "date"
			cell.Content = value
			return cell, true, nil
		}
		number, convertErr := strconv.ParseFloat(strings.TrimSpace(numericText), 64)
		if convertErr == nil && !math.IsNaN(number) {
			cell.Numeric = &number
			cell.DataType = "numeric"
			cell.Content = numericText
			return cell, true, nil
		}
		value := firstNonEmpty(rawValue, formattedValue)
		cell.Character = &value
		cell.DataType = "character"
		cell.Content = value
	}
	return cell, true, nil
}

func parseBool(rawValue, formattedValue string) (bool, bool) {
	for _, value := range []string{rawValue, formattedValue} {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true":
			return true, true
		case "0", "false":
			return false, true
		}
	}
	return false, false
}

func boolText(value bool) string {
	if value {
		return "TRUE"
	}
	return "FALSE"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

var customDateToken = regexp.MustCompile(`[ymdhs]`)

func isDateStyle(
	file *excelize.File,
	sheet string,
	address string,
	cache map[int]bool,
) bool {
	styleID, err := file.GetCellStyle(sheet, address)
	if err != nil {
		return false
	}
	if result, ok := cache[styleID]; ok {
		return result
	}
	style, err := file.GetStyle(styleID)
	if err != nil {
		return false
	}
	result := isDateFormat(style)
	cache[styleID] = result
	return result
}

func isDateFormat(style *excelize.Style) bool {
	if style == nil {
		return false
	}
	if style.CustomNumFmt != nil {
		format := *style.CustomNumFmt
		format = stripQuotedLiterals(format)
		format = strings.ToLower(format)
		return customDateToken.MatchString(format)
	}
	switch {
	case style.NumFmt >= 14 && style.NumFmt <= 22:
		return true
	case style.NumFmt >= 27 && style.NumFmt <= 36:
		return true
	case style.NumFmt >= 45 && style.NumFmt <= 47:
		return true
	case style.NumFmt >= 50 && style.NumFmt <= 58:
		return true
	default:
		return false
	}
}

func stripQuotedLiterals(format string) string {
	var builder strings.Builder
	inQuote := false
	escaped := false
	for _, character := range format {
		if escaped {
			escaped = false
			continue
		}
		if character == '\\' {
			escaped = true
			continue
		}
		if character == '"' {
			inQuote = !inQuote
			continue
		}
		if !inQuote && character != '[' && character != ']' {
			builder.WriteRune(character)
		}
	}
	return builder.String()
}
