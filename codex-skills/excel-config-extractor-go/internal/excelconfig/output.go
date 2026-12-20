package excelconfig

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// OutputRecord is one finalized output row with stable column order.
type OutputRecord struct {
	Columns []string
	Values  []Value
}

// Value returns the value for a named output column.
func (r OutputRecord) Value(name string) (Value, bool) {
	for index, column := range r.Columns {
		if column == name {
			return r.Values[index], true
		}
	}
	return NullValue(), false
}

// Map returns the record as a name-to-value map.
func (r OutputRecord) Map() map[string]Value {
	result := make(map[string]Value, len(r.Columns))
	for index, column := range r.Columns {
		result[column] = r.Values[index]
	}
	return result
}

type rawRecord struct {
	order  []string
	values map[string]Value
}

func newRawRecord() *rawRecord {
	return &rawRecord{values: make(map[string]Value)}
}

func (r *rawRecord) set(name string, value Value) {
	if _, exists := r.values[name]; !exists {
		r.order = append(r.order, name)
	}
	r.values[name] = value
}

func (r *rawRecord) remove(name string) {
	if _, exists := r.values[name]; !exists {
		return
	}
	delete(r.values, name)
	filtered := r.order[:0]
	for _, item := range r.order {
		if item != name {
			filtered = append(filtered, item)
		}
	}
	r.order = filtered
}

func finalizeOutputRecord(record *rawRecord, config *Config) OutputRecord {
	output := config.Output
	omitted := make(map[string]bool, len(output.OmitColumns))
	for _, column := range output.OmitColumns {
		omitted[column] = true
	}
	result := OutputRecord{}
	for _, technicalName := range record.order {
		if omitted[technicalName] {
			continue
		}
		value := record.values[technicalName]
		if len(output.BooleanLabels) > 0 && value.kind == ValueBool {
			value = TextValue(booleanLabel(output.BooleanLabels, value.boolean))
		}
		if output.EmptyText != nil && value.kind == ValueText && value.text == "" {
			value = TextValue(*output.EmptyText)
		}
		displayName := technicalName
		if label, ok := output.Labels.Values[technicalName]; ok && label != "" {
			displayName = label
		}
		result.Columns = append(result.Columns, displayName)
		result.Values = append(result.Values, value)
	}
	return result
}

func booleanLabel(labels map[string]string, value bool) string {
	candidates := []string{"false", "FALSE"}
	fallback := "FALSE"
	if value {
		candidates = []string{"true", "TRUE"}
		fallback = "TRUE"
	}
	for _, candidate := range candidates {
		if label, ok := labels[candidate]; ok {
			return label
		}
	}
	for key, label := range labels {
		if strings.EqualFold(key, candidates[0]) {
			return label
		}
	}
	return fallback
}

func statusLabels(config *Config) StatusLabels {
	result := config.Output.StatusLabels
	result.OK = defaultValue(result.OK, "通过")
	result.Failed = defaultValue(result.Failed, "校验失败")
	result.Error = defaultValue(result.Error, "读取异常")
	return result
}

func includeDiagnostics(config *Config) bool {
	return config.Output.IncludeDiagnostics == nil || *config.Output.IncludeDiagnostics
}

// WriteXLSX writes finalized records to an XLSX file atomically.
func WriteXLSX(path string, records []OutputRecord) error {
	if len(records) == 0 {
		return fmt.Errorf("no records to write")
	}
	columns := records[0].Columns
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	sheet := "Results"
	if err := file.SetSheetName("Sheet1", sheet); err != nil {
		return fmt.Errorf("name output sheet: %w", err)
	}
	for index, column := range columns {
		cell, err := excelize.CoordinatesToCellName(index+1, 1)
		if err != nil {
			return fmt.Errorf("format header cell: %w", err)
		}
		if err := file.SetCellValue(sheet, cell, column); err != nil {
			return fmt.Errorf("write header %q: %w", column, err)
		}
	}
	for rowIndex, record := range records {
		if len(record.Values) != len(columns) {
			return fmt.Errorf("record %d has %d values, want %d", rowIndex+1, len(record.Values), len(columns))
		}
		for columnIndex, value := range record.Values {
			if value.IsNull() {
				continue
			}
			cell, err := excelize.CoordinatesToCellName(columnIndex+1, rowIndex+2)
			if err != nil {
				return fmt.Errorf("format data cell: %w", err)
			}
			if err := file.SetCellValue(sheet, cell, value.Interface()); err != nil {
				return fmt.Errorf("write cell %s: %w", cell, err)
			}
		}
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create output directory %q: %w", directory, err)
	}
	temporary, err := os.CreateTemp(directory, ".excel-extractor-*.xlsx")
	if err != nil {
		return fmt.Errorf("create temporary output file: %w", err)
	}
	tempPath := temporary.Name()
	if closeErr := temporary.Close(); closeErr != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("close temporary output file: %w", closeErr)
	}
	if err := file.SaveAs(tempPath); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("write workbook: %w", err)
	}
	if err := replaceOutputFile(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

func replaceOutputFile(temporary, destination string) error {
	backup := ""
	if _, err := os.Stat(destination); err == nil {
		backup = destination + ".previous-" + time.Now().Format("20060102150405.000000000")
		if err := os.Rename(destination, backup); err != nil {
			return fmt.Errorf("back up existing output: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect output destination: %w", err)
	}
	if err := os.Rename(temporary, destination); err != nil {
		if backup != "" {
			_ = os.Rename(backup, destination)
		}
		return fmt.Errorf("replace output file: %w", err)
	}
	if backup != "" {
		if err := os.Remove(backup); err != nil {
			return fmt.Errorf("remove previous output backup: %w", err)
		}
	}
	return nil
}

// WriteInspectCSV writes cells in the inspect command's stable CSV schema.
func WriteInspectCSV(writer io.Writer, cells []Cell) error {
	csvWriter := csv.NewWriter(writer)
	if err := csvWriter.Write([]string{
		"sheet",
		"address",
		"row",
		"col",
		"character",
		"numeric",
		"logical",
		"date",
		"data_type",
		"formula",
		"content",
	}); err != nil {
		return fmt.Errorf("write inspect header: %w", err)
	}
	for _, cell := range cells {
		row := []string{
			cell.Sheet,
			cell.Address,
			strconv.Itoa(cell.Row),
			strconv.Itoa(cell.Col),
			optionalText(cell.Character),
			optionalNumber(cell.Numeric),
			optionalBool(cell.Logical),
			optionalText(cell.Date),
			cell.DataType,
			cell.Formula,
			cell.Content,
		}
		if err := csvWriter.Write(row); err != nil {
			return fmt.Errorf("write inspect row: %w", err)
		}
	}
	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		return fmt.Errorf("flush inspect CSV: %w", err)
	}
	return nil
}

func optionalText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalNumber(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'g', -1, 64)
}

func optionalBool(value *bool) string {
	if value == nil {
		return ""
	}
	return boolText(*value)
}
