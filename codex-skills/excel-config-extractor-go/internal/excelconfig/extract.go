package excelconfig

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

type extractionContext struct {
	cells     []Cell
	textCells []textCell
	anchors   map[string]*textCell
	tables    map[string]*tableData
	values    map[string]Value
}

type anchorDiagnostic struct {
	Address string `json:"address"`
	Label   string `json:"label"`
	Row     int    `json:"row"`
	Column  string `json:"column"`
}

type tableDiagnostic struct {
	Driver  string            `json:"driver"`
	Columns map[string]string `json:"columns"`
	Rows    []int             `json:"rows"`
}

type rowCheckDiagnostic struct {
	Passed         bool  `json:"passed"`
	ViolationCount int   `json:"violation_count"`
	ViolatingRows  []int `json:"violating_rows"`
}

type extractionDiagnostics struct {
	Anchors   map[string]*anchorDiagnostic  `json:"anchors"`
	Tables    map[string]tableDiagnostic    `json:"tables"`
	RowChecks map[string]rowCheckDiagnostic `json:"row_checks"`
}

// ProcessWorkbook extracts one workbook and converts extraction failures into
// a schema-complete failure record.
func ProcessWorkbook(path string, config *Config) OutputRecord {
	record, err := ExtractWorkbook(path, config)
	if err != nil {
		return failureRecord(path, config, err)
	}
	return record
}

// ExtractWorkbook extracts one workbook using a validated config.
func ExtractWorkbook(path string, config *Config) (OutputRecord, error) {
	cells, err := ReadWorkbook(path, config.Sheet)
	if err != nil {
		return OutputRecord{}, err
	}
	textCells := textCellIndex(cells)
	context := &extractionContext{
		cells:     cells,
		textCells: textCells,
		anchors:   make(map[string]*textCell),
		tables:    make(map[string]*tableData),
		values:    make(map[string]Value),
	}
	diagnostics := extractionDiagnostics{
		Anchors:   make(map[string]*anchorDiagnostic),
		Tables:    make(map[string]tableDiagnostic),
		RowChecks: make(map[string]rowCheckDiagnostic),
	}
	notes := make([]string, 0)
	hardErrors := make([]string, 0)
	raw := newRawRecord()
	raw.set("file_name", TextValue(filepath.Base(path)))
	context.values["file_name"] = TextValue(filepath.Base(path))

	for _, anchorName := range config.Anchors.Keys {
		hit, err := resolveAnchor(textCells, config.Anchors.Values[anchorName])
		if err != nil {
			return OutputRecord{}, err
		}
		context.anchors[anchorName] = hit
		if hit == nil {
			notes = append(notes, "未找到 anchor："+anchorName)
			diagnostics.Anchors[anchorName] = nil
			continue
		}
		columnName, _ := excelize.ColumnNumberToName(hit.Cell.Col)
		diagnostics.Anchors[anchorName] = &anchorDiagnostic{
			Address: hit.Cell.Address,
			Label:   hit.Label,
			Row:     hit.Cell.Row,
			Column:  columnName,
		}
	}

	for _, fieldName := range config.Fields.Keys {
		field := config.Fields.Values[fieldName]
		value, found, err := resolveFieldLocator(textCells, cells, field.Locator, path)
		if err != nil {
			return OutputRecord{}, fmt.Errorf("字段 %s: %w", fieldName, err)
		}
		if !found {
			value = NullValue()
		} else {
			value = normalizeFieldValue(value, field)
		}
		raw.set(fieldName, value)
		context.values[fieldName] = value
		if !found && field.Required {
			hardErrors = append(hardErrors, "必填字段未识别："+fieldName)
		}
	}

	for _, tableName := range config.Tables.Keys {
		table := config.Tables.Values[tableName]
		beforeRow := 0
		if table.Before != "" {
			before := context.anchors[table.Before]
			if before == nil {
				return OutputRecord{}, fmt.Errorf("表 %s 的 before anchor 未找到：%s", tableName, table.Before)
			}
			beforeRow = before.Cell.Row
		}
		resolved, err := resolveTableColumns(cells, textCells, table, beforeRow)
		if err != nil {
			return OutputRecord{}, fmt.Errorf("表 %s: %w", tableName, err)
		}
		rows := append([]int{}, resolved.Rows...)
		if table.After != "" {
			after := context.anchors[table.After]
			if after == nil {
				return OutputRecord{}, fmt.Errorf("表 %s 的 after anchor 未找到：%s", tableName, table.After)
			}
			rows = filterRowsAfter(rows, after.Cell.Row)
		}
		context.tables[tableName] = buildTableData(cells, table, resolved, rows)
		diagnostics.Tables[tableName] = tableDiagnostic{
			Driver:  resolved.Driver,
			Columns: resolved.ColumnLetters,
			Rows:    rows,
		}
	}

	for _, metricName := range config.Metrics.Keys {
		metric := config.Metrics.Values[metricName]
		value, err := computeMetric(metricName, metric, context)
		if err != nil {
			return OutputRecord{}, err
		}
		raw.set(metricName, value)
		context.values[metricName] = value
	}

	fieldAndMetricValues := make(map[string]Value, config.Fields.Len()+config.Metrics.Len())
	for _, fieldName := range config.Fields.Keys {
		fieldAndMetricValues[fieldName] = context.values[fieldName]
	}
	for _, metricName := range config.Metrics.Keys {
		fieldAndMetricValues[metricName] = context.values[metricName]
	}

	rowCheckFailed := false
	for _, checkName := range config.RowChecks.Keys {
		check := config.RowChecks.Values[checkName]
		table, ok := context.tables[check.Table]
		if !ok {
			return OutputRecord{}, fmt.Errorf("row check 引用的表尚未提取：%s", check.Table)
		}
		outcome, err := runRowCheck(check, table)
		if err != nil {
			return OutputRecord{}, fmt.Errorf("row check %s: %w", checkName, err)
		}
		raw.set(checkName+"_passed", BoolValue(outcome.Passed))
		raw.set(checkName+"_violation_count", NumberValue(float64(outcome.ViolationCount)))
		raw.set(checkName+"_violating_rows", TextValue(violatingRowsText(outcome.ViolatingRows)))
		diagnostics.RowChecks[checkName] = rowCheckDiagnostic{
			Passed:         outcome.Passed,
			ViolationCount: outcome.ViolationCount,
			ViolatingRows:  outcome.ViolatingRows,
		}
		if outcome.Enforce && !outcome.Passed {
			rowCheckFailed = true
			label := defaultValue(check.Label, checkName)
			notes = append(
				notes,
				label+"未通过，涉及行："+violatingRowsText(outcome.ViolatingRows),
			)
		}
	}

	validationFailed := rowCheckFailed
	for _, validationName := range config.Validations.Keys {
		validation := config.Validations.Values[validationName]
		outcome := applyValidation(validation, fieldAndMetricValues)
		outputName := defaultValue(validation.Output, validationName)
		raw.set(outputName, BoolValue(outcome.Value))
		if !outcome.Value {
			validationFailed = true
			if outcome.Note != nil && *outcome.Note != "" {
				notes = append(notes, *outcome.Note)
			}
		}
	}

	labels := statusLabels(config)
	status := labels.OK
	switch {
	case len(hardErrors) > 0:
		status = labels.Error
	case validationFailed:
		status = labels.Failed
	}
	raw.set("status", TextValue(status))
	allNotes := append(append([]string{}, hardErrors...), notes...)
	nonEmptyNotes := make([]string, 0, len(allNotes))
	for _, note := range allNotes {
		if strings.TrimSpace(note) != "" {
			nonEmptyNotes = append(nonEmptyNotes, note)
		}
	}
	raw.set("note", TextValue(strings.Join(nonEmptyNotes, "；")))
	if includeDiagnostics(config) {
		encoded, err := json.Marshal(diagnostics)
		if err != nil {
			return OutputRecord{}, fmt.Errorf("encode diagnostics: %w", err)
		}
		raw.set("diagnostics", TextValue(string(encoded)))
	}
	return finalizeOutputRecord(raw, config), nil
}

func failureRecord(path string, config *Config, extractErr error) OutputRecord {
	raw := newRawRecord()
	raw.set("file_name", TextValue(filepath.Base(path)))
	for _, fieldName := range config.Fields.Keys {
		raw.set(fieldName, NullValue())
	}
	for _, metricName := range config.Metrics.Keys {
		raw.set(metricName, NullValue())
	}
	for _, checkName := range config.RowChecks.Keys {
		raw.set(checkName+"_passed", BoolValue(false))
		raw.set(checkName+"_violation_count", NullValue())
		raw.set(checkName+"_violating_rows", NullValue())
	}
	for _, validationName := range config.Validations.Keys {
		validation := config.Validations.Values[validationName]
		raw.set(defaultValue(validation.Output, validationName), BoolValue(false))
	}
	raw.set("status", TextValue(statusLabels(config).Error))
	raw.set("note", TextValue("文件读取失败："+extractErr.Error()))
	if includeDiagnostics(config) {
		raw.set("diagnostics", NullValue())
	}
	return finalizeOutputRecord(raw, config)
}

func filterRowsAfter(rows []int, anchorRow int) []int {
	filtered := make([]int, 0, len(rows))
	for _, row := range rows {
		if row > anchorRow {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

// StatusColumnName returns the finalized output column name for status.
func StatusColumnName(config *Config) string {
	if label, ok := config.Output.Labels.Values["status"]; ok && label != "" {
		return label
	}
	return "status"
}

// FailedCount counts records whose finalized status is not the configured OK
// label.
func FailedCount(records []OutputRecord, config *Config) (int, error) {
	column := StatusColumnName(config)
	okLabel := statusLabels(config).OK
	failed := 0
	for _, record := range records {
		value, ok := record.Value(column)
		if !ok {
			return 0, fmt.Errorf("输出结果缺少状态列 %q", column)
		}
		if value.String() != okLabel {
			failed++
		}
	}
	return failed, nil
}
