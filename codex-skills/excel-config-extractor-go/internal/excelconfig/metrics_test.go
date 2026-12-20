package excelconfig

import (
	"strings"
	"testing"
)

func TestComputeTableMetrics(t *testing.T) {
	t.Parallel()
	context := &extractionContext{
		tables: map[string]*tableData{
			"items": {
				Rows: []int{6, 7, 8},
				Columns: map[string][]Value{
					"score":  {NumberValue(10), NullValue(), NumberValue(20)},
					"weight": {NumberValue(1), NumberValue(2), NullValue()},
					"label":  {TextValue("a"), TextValue("b"), NullValue()},
				},
			},
		},
	}
	tests := []struct {
		name   string
		metric MetricConfig
		want   string
	}{
		{
			name: "weighted sum ignores missing pairs",
			metric: MetricConfig{
				Kind:         "weighted_sum",
				Table:        "items",
				ValueColumn:  "score",
				WeightColumn: "weight",
			},
			want: "10",
		},
		{
			name: "sum",
			metric: MetricConfig{
				Kind:   "sum",
				Table:  "items",
				Column: "score",
			},
			want: "30",
		},
		{
			name: "mean",
			metric: MetricConfig{
				Kind:   "mean",
				Table:  "items",
				Column: "score",
			},
			want: "15",
		},
		{
			name: "count",
			metric: MetricConfig{
				Kind:   "count",
				Table:  "items",
				Column: "score",
			},
			want: "2",
		},
		{
			name: "first",
			metric: MetricConfig{
				Kind:   "first",
				Table:  "items",
				Column: "label",
			},
			want: "a",
		},
		{
			name: "last",
			metric: MetricConfig{
				Kind:   "last",
				Table:  "items",
				Column: "label",
			},
			want: "b",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			value, err := computeMetric("metric", test.metric, context)
			if err != nil {
				t.Fatal(err)
			}
			if value.String() != test.want {
				t.Fatalf("value = %q, want %q", value.String(), test.want)
			}
		})
	}
}

func TestApplyValidationCases(t *testing.T) {
	t.Parallel()
	values := map[string]Value{
		"left":   NumberValue(10),
		"right":  NumberValue(10.02),
		"tax":    NumberValue(0.1),
		"empty":  NullValue(),
		"text":   TextValue(""),
		"number": TextValue("12.5"),
	}
	tests := []struct {
		name     string
		config   ValidationConfig
		wantPass bool
		wantNote string
	}{
		{
			name: "numeric equal passes within tolerance",
			config: ValidationConfig{
				Kind:      "numeric_equal",
				Left:      "left",
				Right:     "right",
				Tolerance: ptr(0.02),
			},
			wantPass: true,
		},
		{
			name: "numeric equal fails with note",
			config: ValidationConfig{
				Kind:  "numeric_equal",
				Left:  "left",
				Right: "right",
			},
			wantPass: false,
			wantNote: "差值=-0.02",
		},
		{
			name: "numeric range parses numeric text",
			config: ValidationConfig{
				Kind:  "numeric_range",
				Value: "number",
				Min:   ptr(10.0),
				Max:   ptr(20.0),
			},
			wantPass: true,
		},
		{
			name: "missing range can skip",
			config: ValidationConfig{
				Kind:          "numeric_range",
				Value:         "empty",
				SkipIfMissing: true,
			},
			wantPass: false,
		},
		{
			name: "required catches missing and empty text",
			config: ValidationConfig{
				Kind:   "required",
				Fields: FlexStrings{"empty", "text"},
				FieldLabels: map[string]string{
					"empty": "空值",
					"text":  "空文本",
				},
			},
			wantPass: false,
			wantNote: "必填字段未填写：空值、空文本",
		},
		{
			name: "required passes",
			config: ValidationConfig{
				Kind:   "required",
				Fields: FlexStrings{"tax"},
			},
			wantPass: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			outcome := applyValidation(test.config, values)
			if outcome.Value != test.wantPass {
				t.Fatalf("value = %t, want %t", outcome.Value, test.wantPass)
			}
			if strings.HasPrefix(test.wantNote, "差值=") {
				if outcome.Note == nil || !strings.Contains(*outcome.Note, test.wantNote) {
					t.Fatalf("note = %#v", outcome.Note)
				}
				return
			}
			if test.wantNote != "" {
				if outcome.Note == nil || *outcome.Note != test.wantNote {
					t.Fatalf("note = %#v, want %q", outcome.Note, test.wantNote)
				}
			}
		})
	}
}

func TestComputeArithmeticMetric(t *testing.T) {
	t.Parallel()
	context := &extractionContext{
		values: map[string]Value{
			"left":  NumberValue(10),
			"right": NumberValue(2),
			"zero":  NumberValue(0),
		},
	}
	tests := []struct {
		name   string
		metric MetricConfig
		want   string
	}{
		{
			name: "add offsets",
			metric: MetricConfig{
				Kind:      "arithmetic",
				Operation: "add",
				Left:      "left",
				Right:     "right",
				LeftAdd:   ptr(1.0),
			},
			want: "13",
		},
		{
			name: "subtract",
			metric: MetricConfig{
				Kind:      "arithmetic",
				Operation: "subtract",
				Left:      "left",
				Right:     "right",
			},
			want: "8",
		},
		{
			name: "multiply",
			metric: MetricConfig{
				Kind:      "arithmetic",
				Operation: "multiply",
				Left:      "left",
				Right:     "right",
			},
			want: "20",
		},
		{
			name: "divide",
			metric: MetricConfig{
				Kind:      "arithmetic",
				Operation: "divide",
				Left:      "left",
				Right:     "right",
			},
			want: "5",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			value, err := computeMetric("metric", test.metric, context)
			if err != nil {
				t.Fatal(err)
			}
			if value.String() != test.want {
				t.Fatalf("value = %q, want %q", value.String(), test.want)
			}
		})
	}
	if value, err := computeMetric("metric", MetricConfig{
		Kind:         "arithmetic",
		Operation:    "divide",
		Left:         "left",
		Right:        "zero",
		AllowMissing: true,
	}, context); err != nil || !value.IsNull() {
		t.Fatalf("divide by zero allow_missing = %#v, err = %v", value, err)
	}
}
