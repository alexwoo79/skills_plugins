// Package excelconfig implements config-driven extraction and validation for
// irregular Excel workbooks.
package excelconfig

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	supportedLocators = []string{
		"label_value",
		"regex_match",
		"text_contains",
		"fixed_cell",
		"file_name_stem",
	}
	supportedAnchorLocators = []string{
		"text_contains",
		"text_equals",
		"regex",
	}
	supportedColumnLocators = []string{
		"header",
		"numeric_left_of",
		"numeric_right_of",
		"fixed_column",
	}
	supportedMetrics = []string{
		"weighted_sum",
		"sum",
		"mean",
		"count",
		"first",
		"last",
		"numeric_right_of_anchor",
		"arithmetic",
	}
	supportedValidations = []string{
		"numeric_equal",
		"numeric_range",
		"required",
	}
	supportedRowOperations = []string{
		"identity",
		"sum",
		"multiply",
		"subtract",
		"divide",
	}
	supportedComparators = []string{
		"equal",
		"not_equal",
		"less_than",
		"less_or_equal",
		"greater_than",
		"greater_or_equal",
	}
	supportedArithmeticOperations = []string{
		"add",
		"subtract",
		"multiply",
		"divide",
	}
)

// OrderedMap preserves YAML mapping order while still supporting keyed lookup.
type OrderedMap[T any] struct {
	Keys   []string
	Values map[string]T
}

// UnmarshalYAML decodes a mapping in source order.
func (m *OrderedMap[T]) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == 0 || (node.Kind == yaml.ScalarNode && node.Tag == "!!null") {
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("expected mapping, got YAML node kind %d", node.Kind)
	}
	m.Keys = make([]string, 0, len(node.Content)/2)
	m.Values = make(map[string]T, len(node.Content)/2)
	for index := 0; index+1 < len(node.Content); index += 2 {
		keyNode := node.Content[index]
		valueNode := node.Content[index+1]
		var value T
		if err := valueNode.Decode(&value); err != nil {
			return fmt.Errorf("%s: %w", keyNode.Value, err)
		}
		if _, exists := m.Values[keyNode.Value]; exists {
			return fmt.Errorf("duplicate key %q", keyNode.Value)
		}
		m.Keys = append(m.Keys, keyNode.Value)
		m.Values[keyNode.Value] = value
	}
	return nil
}

// Len reports the number of keys in the mapping.
func (m OrderedMap[T]) Len() int {
	return len(m.Keys)
}

// Has reports whether key exists in the mapping.
func (m OrderedMap[T]) Has(key string) bool {
	_, ok := m.Values[key]
	return ok
}

// FlexStrings accepts either a scalar string or a YAML sequence of strings.
type FlexStrings []string

// UnmarshalYAML decodes a scalar or sequence into a string slice.
func (f *FlexStrings) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag == "!!null" {
			*f = nil
			return nil
		}
		*f = []string{node.Value}
		return nil
	case yaml.SequenceNode:
		values := make([]string, 0, len(node.Content))
		for _, item := range node.Content {
			if item.Kind != yaml.ScalarNode {
				return fmt.Errorf("expected string sequence item, got YAML node kind %d", item.Kind)
			}
			values = append(values, item.Value)
		}
		*f = values
		return nil
	case 0:
		return nil
	default:
		return fmt.Errorf("expected string or string sequence, got YAML node kind %d", node.Kind)
	}
}

// FlexString accepts YAML scalars such as an integer schema version.
type FlexString string

// UnmarshalYAML stores any scalar value as text.
func (f *FlexString) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("expected scalar, got YAML node kind %d", node.Kind)
	}
	*f = FlexString(node.Value)
	return nil
}

// SheetSelector selects a worksheet by one-based index or by name.
type SheetSelector struct {
	Index int
	Name  string
	Set   bool
}

// UnmarshalYAML decodes a one-based sheet index or worksheet name.
func (s *SheetSelector) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("sheet must be a name or one-based index")
	}
	s.Set = true
	if node.Tag == "!!int" {
		index, err := strconv.Atoi(node.Value)
		if err != nil || index < 1 {
			return fmt.Errorf("invalid sheet index %q", node.Value)
		}
		s.Index = index
		return nil
	}
	s.Name = node.Value
	return nil
}

// Config is the YAML extraction definition.
type Config struct {
	SchemaVersion FlexString                   `yaml:"schema_version"`
	Name          string                       `yaml:"name"`
	Files         FileConfig                   `yaml:"files"`
	Sheet         SheetSelector                `yaml:"sheet"`
	Fields        OrderedMap[FieldConfig]      `yaml:"fields"`
	Anchors       OrderedMap[AnchorConfig]     `yaml:"anchors"`
	Tables        OrderedMap[TableConfig]      `yaml:"tables"`
	Metrics       OrderedMap[MetricConfig]     `yaml:"metrics"`
	Validations   OrderedMap[ValidationConfig] `yaml:"validations"`
	RowChecks     OrderedMap[RowCheckConfig]   `yaml:"row_checks"`
	Output        OutputConfig                 `yaml:"output"`
}

// FileConfig controls workbook discovery for batch extraction.
type FileConfig struct {
	Pattern   string      `yaml:"pattern"`
	Recursive bool        `yaml:"recursive"`
	Exclude   FlexStrings `yaml:"exclude"`
}

// FieldConfig extracts one workbook-level field.
type FieldConfig struct {
	Locator   FieldLocator    `yaml:"locator"`
	Normalize NormalizeConfig `yaml:"normalize"`
	Required  bool            `yaml:"required"`
}

// NormalizeConfig controls field value normalization.
type NormalizeConfig struct {
	RemoveWhitespace bool `yaml:"remove_whitespace"`
}

// FieldLocator identifies a field in a worksheet.
type FieldLocator struct {
	Kind    string      `yaml:"kind"`
	Label   string      `yaml:"label"`
	Labels  FlexStrings `yaml:"labels"`
	Pattern string      `yaml:"pattern"`
	Group   int         `yaml:"group"`
	Value   string      `yaml:"value"`
	Values  FlexStrings `yaml:"values"`
	Address string      `yaml:"address"`
}

// AnchorConfig identifies a boundary cell or label.
type AnchorConfig struct {
	Kind       string      `yaml:"kind"`
	Value      string      `yaml:"value"`
	Values     FlexStrings `yaml:"values"`
	Pattern    string      `yaml:"pattern"`
	Occurrence string      `yaml:"occurrence"`
}

// TableConfig extracts repeated detail rows driven by a numeric column.
type TableConfig struct {
	Before  string                   `yaml:"before"`
	After   string                   `yaml:"after"`
	Driver  string                   `yaml:"driver"`
	Columns OrderedMap[ColumnConfig] `yaml:"columns"`
}

// ColumnConfig identifies one table column.
type ColumnConfig struct {
	Kind       string      `yaml:"kind"`
	Text       string      `yaml:"text"`
	Values     FlexStrings `yaml:"values"`
	Match      string      `yaml:"match"`
	RelativeTo string      `yaml:"relative_to"`
	Coverage   string      `yaml:"coverage"`
	Choose     string      `yaml:"choose"`
	FillDown   bool        `yaml:"fill_down"`
	ValueType  string      `yaml:"value_type"`
	Column     int         `yaml:"column"`
}

// MetricConfig computes one workbook-level numeric or text metric.
type MetricConfig struct {
	Kind         string   `yaml:"kind"`
	Table        string   `yaml:"table"`
	ValueColumn  string   `yaml:"value_column"`
	WeightColumn string   `yaml:"weight_column"`
	Column       string   `yaml:"column"`
	Anchor       string   `yaml:"anchor"`
	Choose       string   `yaml:"choose"`
	Percent      string   `yaml:"percent"`
	AllowMissing bool     `yaml:"allow_missing"`
	Left         string   `yaml:"left"`
	Right        string   `yaml:"right"`
	LeftAdd      *float64 `yaml:"left_add"`
	RightAdd     *float64 `yaml:"right_add"`
	Operation    string   `yaml:"operation"`
}

// ValidationConfig defines a workbook-level validation.
type ValidationConfig struct {
	Kind           string            `yaml:"kind"`
	Left           string            `yaml:"left"`
	Right          string            `yaml:"right"`
	LeftLabel      string            `yaml:"left_label"`
	RightLabel     string            `yaml:"right_label"`
	Tolerance      *float64          `yaml:"tolerance"`
	MissingMessage string            `yaml:"missing_message"`
	Value          string            `yaml:"value"`
	Label          string            `yaml:"label"`
	Min            *float64          `yaml:"min"`
	Max            *float64          `yaml:"max"`
	SkipIfMissing  bool              `yaml:"skip_if_missing"`
	Fields         FlexStrings       `yaml:"fields"`
	FieldLabels    map[string]string `yaml:"field_labels"`
	Output         string            `yaml:"output"`
}

// RowCheckConfig defines a comparison applied to every extracted table row.
type RowCheckConfig struct {
	Table      string   `yaml:"table"`
	Left       RowSide  `yaml:"left"`
	Right      RowSide  `yaml:"right"`
	Comparator string   `yaml:"comparator"`
	Tolerance  *float64 `yaml:"tolerance"`
	Enforce    *bool    `yaml:"enforce"`
	Label      string   `yaml:"label"`
}

// RowSide is one operand of a row-level check.
type RowSide struct {
	Columns   FlexStrings
	Operation string
}

// UnmarshalYAML accepts a column name or an object with columns and operation.
func (s *RowSide) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		s.Columns = FlexStrings{node.Value}
		s.Operation = "identity"
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("row check side must be a column name or mapping")
	}
	type rawSide struct {
		Columns   FlexStrings `yaml:"columns"`
		Column    FlexStrings `yaml:"column"`
		Operation string      `yaml:"operation"`
	}
	var raw rawSide
	if err := node.Decode(&raw); err != nil {
		return err
	}
	s.Columns = raw.Columns
	if len(s.Columns) == 0 {
		s.Columns = raw.Column
	}
	s.Operation = raw.Operation
	if s.Operation == "" {
		s.Operation = "identity"
	}
	return nil
}

// OutputConfig controls column naming and serialization.
type OutputConfig struct {
	IncludeDiagnostics *bool              `yaml:"include_diagnostics"`
	EmptyText          *string            `yaml:"empty_text"`
	OmitColumns        FlexStrings        `yaml:"omit_columns"`
	Labels             OrderedMap[string] `yaml:"labels"`
	BooleanLabels      map[string]string  `yaml:"boolean_labels"`
	StatusLabels       StatusLabels       `yaml:"status_labels"`
}

// StatusLabels maps internal statuses to user-facing labels.
type StatusLabels struct {
	OK     string `yaml:"ok"`
	Failed string `yaml:"failed"`
	Error  string `yaml:"error"`
}

// ValidationResult reports configuration errors and warnings.
type ValidationResult struct {
	Valid    bool
	Errors   []string
	Warnings []string
}

// LoadConfig reads and validates a YAML extraction config.
func LoadConfig(path string) (*Config, error) {
	config, err := ReadConfig(path)
	if err != nil {
		return nil, err
	}
	validation := ValidateConfig(config)
	if !validation.Valid {
		return nil, fmt.Errorf("config validation failed:\n- %s", strings.Join(validation.Errors, "\n- "))
	}
	return config, nil
}

// ReadConfig reads and decodes a YAML extraction config without validating it.
func ReadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("decode config %q: %w", path, err)
	}
	return &config, nil
}

// ValidateConfig checks the declarative contract for supported operations.
func ValidateConfig(config *Config) ValidationResult {
	result := ValidationResult{}
	addError := func(message string) {
		result.Errors = append(result.Errors, message)
	}
	addWarning := func(message string) {
		result.Warnings = append(result.Warnings, message)
	}

	if string(config.SchemaVersion) != "1" {
		addError("schema_version 必须为 1")
	}
	if strings.TrimSpace(config.Name) == "" {
		addError("缺少 name")
	}

	for _, fieldName := range config.Fields.Keys {
		field := config.Fields.Values[fieldName]
		if !containsString(supportedLocators, field.Locator.Kind) {
			addError(fmt.Sprintf("fields.%s.locator.kind 不支持：%s", fieldName, displayValue(field.Locator.Kind)))
		}
	}

	for _, anchorName := range config.Anchors.Keys {
		anchor := config.Anchors.Values[anchorName]
		if !containsString(supportedAnchorLocators, anchor.Kind) {
			addError(fmt.Sprintf("anchors.%s.kind 不支持：%s", anchorName, displayValue(anchor.Kind)))
		}
	}

	if config.Tables.Len() == 0 {
		addError("tables 至少需要一个表定义")
	}
	for _, tableName := range config.Tables.Keys {
		table := config.Tables.Values[tableName]
		if table.Columns.Len() == 0 {
			addError(fmt.Sprintf("tables.%s.columns 不能为空", tableName))
			continue
		}
		if table.Before != "" && !config.Anchors.Has(table.Before) {
			addError(fmt.Sprintf("tables.%s.before 引用了不存在的 anchor：%s", tableName, table.Before))
		}
		if table.After != "" && !config.Anchors.Has(table.After) {
			addError(fmt.Sprintf("tables.%s.after 引用了不存在的 anchor：%s", tableName, table.After))
		}
		if table.Driver == "" || !table.Columns.Has(table.Driver) {
			addError(fmt.Sprintf("tables.%s.driver 必须引用 columns 中的列", tableName))
		}
		for _, columnName := range table.Columns.Keys {
			column := table.Columns.Values[columnName]
			if !containsString(supportedColumnLocators, column.Kind) {
				addError(fmt.Sprintf(
					"tables.%s.columns.%s.kind 不支持：%s",
					tableName,
					columnName,
					displayValue(column.Kind),
				))
				continue
			}
			if column.Kind == "numeric_left_of" || column.Kind == "numeric_right_of" {
				if column.RelativeTo == "" || !table.Columns.Has(column.RelativeTo) {
					addError(fmt.Sprintf(
						"tables.%s.columns.%s.relative_to 必须引用同一表的其他列",
						tableName,
						columnName,
					))
				}
			}
		}
	}

	if config.Metrics.Len() == 0 {
		addError("metrics 至少需要一个指标")
	}
	for _, metricName := range config.Metrics.Keys {
		metric := config.Metrics.Values[metricName]
		if !containsString(supportedMetrics, metric.Kind) {
			addError(fmt.Sprintf("metrics.%s.kind 不支持：%s", metricName, displayValue(metric.Kind)))
		}
		switch metric.Kind {
		case "weighted_sum", "sum", "mean", "count", "first", "last":
			if metric.Table == "" || !config.Tables.Has(metric.Table) {
				addError(fmt.Sprintf(
					"metrics.%s.table 引用了不存在的表：%s",
					metricName,
					displayValue(metric.Table),
				))
			}
		case "numeric_right_of_anchor":
			if metric.Anchor == "" || !config.Anchors.Has(metric.Anchor) {
				addError(fmt.Sprintf(
					"metrics.%s.anchor 引用了不存在的 anchor：%s",
					metricName,
					displayValue(metric.Anchor),
				))
			}
		case "arithmetic":
			if !containsString(supportedArithmeticOperations, metric.Operation) {
				addError(fmt.Sprintf(
					"metrics.%s.operation 必须是 add、subtract、multiply 或 divide",
					metricName,
				))
			}
			for _, side := range []struct {
				name  string
				value string
			}{
				{name: "left", value: metric.Left},
				{name: "right", value: metric.Right},
			} {
				if side.value == "" ||
					(!config.Fields.Has(side.value) && !config.Metrics.Has(side.value)) {
					addError(fmt.Sprintf(
						"metrics.%s.%s 引用了不存在的字段或指标：%s",
						metricName,
						side.name,
						displayValue(side.value),
					))
				}
			}
		}
	}

	availableValues := make(map[string]bool, config.Fields.Len()+config.Metrics.Len())
	for _, key := range config.Fields.Keys {
		availableValues[key] = true
	}
	for _, key := range config.Metrics.Keys {
		availableValues[key] = true
	}
	for _, validationName := range config.Validations.Keys {
		validation := config.Validations.Values[validationName]
		if !containsString(supportedValidations, validation.Kind) {
			addError(fmt.Sprintf(
				"validations.%s.kind 不支持：%s",
				validationName,
				displayValue(validation.Kind),
			))
			continue
		}
		switch validation.Kind {
		case "numeric_equal":
			if !availableValues[validation.Left] {
				addError(fmt.Sprintf(
					"validations.%s.left 引用了不存在的字段或指标：%s",
					validationName,
					displayValue(validation.Left),
				))
			}
			if !availableValues[validation.Right] {
				addError(fmt.Sprintf(
					"validations.%s.right 引用了不存在的字段或指标：%s",
					validationName,
					displayValue(validation.Right),
				))
			}
		case "numeric_range":
			if !availableValues[validation.Value] {
				addError(fmt.Sprintf(
					"validations.%s.value 引用了不存在的字段或指标：%s",
					validationName,
					displayValue(validation.Value),
				))
			}
		}
	}

	for _, checkName := range config.RowChecks.Keys {
		check := config.RowChecks.Values[checkName]
		table, ok := config.Tables.Values[check.Table]
		if !ok {
			addError(fmt.Sprintf(
				"row_checks.%s.table 引用了不存在的表：%s",
				checkName,
				displayValue(check.Table),
			))
			continue
		}
		for _, side := range []struct {
			name string
			side RowSide
		}{
			{name: "left", side: check.Left},
			{name: "right", side: check.Right},
		} {
			if len(side.side.Columns) == 0 {
				addError(fmt.Sprintf(
					"row_checks.%s.%s 必须是列名或 {columns, operation} 对象",
					checkName,
					side.name,
				))
			}
			if !containsString(supportedRowOperations, side.side.Operation) {
				addError(fmt.Sprintf(
					"row_checks.%s.%s.operation 不支持：%s",
					checkName,
					side.name,
					displayValue(side.side.Operation),
				))
			}
			for _, column := range side.side.Columns {
				if !table.Columns.Has(column) {
					addError(fmt.Sprintf(
						"row_checks.%s.%s 引用了不存在的表列：%s",
						checkName,
						side.name,
						column,
					))
				}
			}
		}
		if !containsString(supportedComparators, check.Comparator) {
			addError(fmt.Sprintf(
				"row_checks.%s.comparator 不支持：%s",
				checkName,
				displayValue(check.Comparator),
			))
		}
	}

	outputNames := []string{"file_name"}
	outputNames = append(outputNames, config.Fields.Keys...)
	outputNames = append(outputNames, config.Metrics.Keys...)
	for _, validationName := range config.Validations.Keys {
		validation := config.Validations.Values[validationName]
		outputNames = append(outputNames, defaultValue(validation.Output, "validation"))
	}
	for _, checkName := range config.RowChecks.Keys {
		outputNames = append(
			outputNames,
			checkName+"_passed",
			checkName+"_violation_count",
			checkName+"_violating_rows",
		)
	}
	outputNames = append(outputNames, "status", "note", "diagnostics")
	duplicates := duplicateValues(outputNames)
	if len(duplicates) > 0 {
		addError("输出字段名重复：" + strings.Join(duplicates, ", "))
	}
	if config.Fields.Len() == 0 {
		addWarning("没有配置 fields；输出只包含指标、校验和诊断字段")
	}

	result.Valid = len(result.Errors) == 0
	return result
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func displayValue(value string) string {
	if value == "" {
		return "<空>"
	}
	return value
}

func defaultValue(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func duplicateValues(values []string) []string {
	seen := make(map[string]bool, len(values))
	duplicates := make([]string, 0)
	reported := make(map[string]bool)
	for _, value := range values {
		if seen[value] && !reported[value] {
			duplicates = append(duplicates, value)
			reported[value] = true
		}
		seen[value] = true
	}
	return duplicates
}
