package excelconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateBundledConfigs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		path         string
		fields       int
		tables       int
		metrics      int
		validations  int
		warningsWant int
	}{
		{
			name:        "performance responsibility",
			path:        filepath.Join("..", "..", "assets", "performance-responsibility.yaml"),
			fields:      4,
			tables:      1,
			metrics:     2,
			validations: 1,
		},
		{
			name:        "smart design quote validation",
			path:        filepath.Join("..", "..", "assets", "smart-design-quote-validation.yaml"),
			fields:      3,
			tables:      1,
			metrics:     5,
			validations: 4,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			config, err := ReadConfig(test.path)
			if err != nil {
				t.Fatal(err)
			}
			validation := ValidateConfig(config)
			if !validation.Valid {
				t.Fatalf("ValidateConfig() errors = %#v", validation.Errors)
			}
			if config.Fields.Len() != test.fields ||
				config.Tables.Len() != test.tables ||
				config.Metrics.Len() != test.metrics ||
				config.Validations.Len() != test.validations {
				t.Fatalf(
					"config counts = fields:%d tables:%d metrics:%d validations:%d",
					config.Fields.Len(),
					config.Tables.Len(),
					config.Metrics.Len(),
					config.Validations.Len(),
				)
			}
			if len(validation.Warnings) != test.warningsWant {
				t.Fatalf("warnings = %#v", validation.Warnings)
			}
		})
	}
}

func TestValidateConfigRejectsInvalidReferences(t *testing.T) {
	t.Parallel()
	config := &Config{
		SchemaVersion: "2",
		Name:          "",
		Fields: OrderedMap[FieldConfig]{
			Keys: []string{"field"},
			Values: map[string]FieldConfig{
				"field": {Locator: FieldLocator{Kind: "missing_locator"}},
			},
		},
		Anchors: OrderedMap[AnchorConfig]{
			Keys: []string{"anchor"},
			Values: map[string]AnchorConfig{
				"anchor": {Kind: "unsupported"},
			},
		},
		Tables: OrderedMap[TableConfig]{
			Keys: []string{"table"},
			Values: map[string]TableConfig{
				"table": {
					Before: "missing_anchor",
					Driver: "missing_driver",
					Columns: OrderedMap[ColumnConfig]{
						Keys: []string{"column"},
						Values: map[string]ColumnConfig{
							"column": {Kind: "numeric_left_of", RelativeTo: "missing_column"},
						},
					},
				},
			},
		},
		Metrics: OrderedMap[MetricConfig]{
			Keys: []string{"metric"},
			Values: map[string]MetricConfig{
				"metric": {Kind: "arithmetic", Operation: "power", Left: "missing", Right: "missing"},
			},
		},
		Validations: OrderedMap[ValidationConfig]{
			Keys: []string{"check"},
			Values: map[string]ValidationConfig{
				"check": {Kind: "numeric_equal", Left: "missing", Right: "missing"},
			},
		},
		RowChecks: OrderedMap[RowCheckConfig]{
			Keys: []string{"rows"},
			Values: map[string]RowCheckConfig{
				"rows": {
					Table:      "table",
					Left:       RowSide{Columns: FlexStrings{"missing_column"}, Operation: "identity"},
					Right:      RowSide{Columns: FlexStrings{"column"}, Operation: "unsupported"},
					Comparator: "unsupported",
				},
			},
		},
	}
	result := ValidateConfig(config)
	if result.Valid {
		t.Fatal("ValidateConfig() unexpectedly passed")
	}
	joined := strings.Join(result.Errors, "\n")
	for _, expected := range []string{
		"schema_version",
		"缺少 name",
		"fields.field.locator.kind",
		"anchors.anchor.kind",
		"missing_anchor",
		"driver 必须引用",
		"relative_to",
		"metrics.metric.operation",
		"validations.check.left",
		"row_checks.rows.comparator",
	} {
		if !strings.Contains(joined, expected) {
			t.Errorf("errors do not contain %q:\n%s", expected, joined)
		}
	}
}

func TestValidateConfigWarnsWithoutFields(t *testing.T) {
	t.Parallel()
	config := &Config{
		SchemaVersion: "1",
		Name:          "minimal",
		Tables: OrderedMap[TableConfig]{
			Keys: []string{"table"},
			Values: map[string]TableConfig{
				"table": {
					Driver: "score",
					Columns: OrderedMap[ColumnConfig]{
						Keys: []string{"score"},
						Values: map[string]ColumnConfig{
							"score": {Kind: "fixed_column", Column: 1, ValueType: "numeric"},
						},
					},
				},
			},
		},
		Metrics: OrderedMap[MetricConfig]{
			Keys: []string{"metric"},
			Values: map[string]MetricConfig{
				"metric": {Kind: "sum", Table: "table", Column: "score"},
			},
		},
	}
	result := ValidateConfig(config)
	if !result.Valid {
		t.Fatalf("errors = %#v", result.Errors)
	}
	if len(result.Warnings) != 1 || !strings.Contains(result.Warnings[0], "没有配置 fields") {
		t.Fatalf("warnings = %#v", result.Warnings)
	}
}

func TestReadConfigRejectsMalformedYAML(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(path, []byte("name: [unterminated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadConfig(path); err == nil {
		t.Fatal("expected malformed YAML to fail")
	}
}
