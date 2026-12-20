package excelconfig

import "testing"

func TestEvaluateRowSideOperations(t *testing.T) {
	t.Parallel()
	table := &tableData{
		Rows: []int{2, 3},
		Columns: map[string][]Value{
			"a": {NumberValue(2), NumberValue(6)},
			"b": {NumberValue(3), NullValue()},
			"c": {NumberValue(4), NumberValue(2)},
		},
	}
	tests := []struct {
		name      string
		side      RowSide
		wantFirst float64
		wantNaN   bool
	}{
		{
			name:      "identity",
			side:      RowSide{Columns: FlexStrings{"a"}, Operation: "identity"},
			wantFirst: 2,
			wantNaN:   true,
		},
		{
			name:      "sum",
			side:      RowSide{Columns: FlexStrings{"a", "b", "c"}, Operation: "sum"},
			wantFirst: 9,
			wantNaN:   true,
		},
		{
			name:      "multiply",
			side:      RowSide{Columns: FlexStrings{"a", "b"}, Operation: "multiply"},
			wantFirst: 6,
			wantNaN:   true,
		},
		{
			name:      "subtract",
			side:      RowSide{Columns: FlexStrings{"a", "c"}, Operation: "subtract"},
			wantFirst: -2,
			wantNaN:   true,
		},
		{
			name:      "divide",
			side:      RowSide{Columns: FlexStrings{"a", "c"}, Operation: "divide"},
			wantFirst: 0.5,
			wantNaN:   true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := evaluateRowSide(table, test.side)
			if err != nil {
				t.Fatal(err)
			}
			if got[0] != test.wantFirst {
				t.Fatalf("first value = %v, want %v", got[0], test.wantFirst)
			}
		})
	}
}

func TestRunRowCheckComparatorsAndEnforcement(t *testing.T) {
	t.Parallel()
	table := &tableData{
		Rows: []int{6, 7},
		Columns: map[string][]Value{
			"left":  {NumberValue(10), NumberValue(12)},
			"right": {NumberValue(12), NumberValue(10)},
		},
	}
	check := RowCheckConfig{
		Table:      "items",
		Left:       RowSide{Columns: FlexStrings{"left"}, Operation: "identity"},
		Right:      RowSide{Columns: FlexStrings{"right"}, Operation: "identity"},
		Comparator: "less_or_equal",
		Tolerance:  ptr(0.0),
		Enforce:    ptr(false),
	}
	outcome, err := runRowCheck(check, table)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Passed || outcome.ViolationCount != 1 ||
		len(outcome.ViolatingRows) != 1 || outcome.ViolatingRows[0] != 7 ||
		outcome.Enforce {
		t.Fatalf("outcome = %#v", outcome)
	}
	check.Comparator = "not_equal"
	outcome, err = runRowCheck(check, table)
	if err != nil {
		t.Fatal(err)
	}
	if !outcome.Passed || outcome.ViolationCount != 0 {
		t.Fatalf("not_equal outcome = %#v", outcome)
	}
}
