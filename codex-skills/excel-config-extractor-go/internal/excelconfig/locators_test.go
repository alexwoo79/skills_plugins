package excelconfig

import "testing"

func TestResolveFieldLocatorKinds(t *testing.T) {
	t.Parallel()
	nameText := "姓名：李四"
	codeText := "Prefix code ABC-123"
	fixedText := "固定值"
	fixedNumber := 7.5
	cells := []Cell{
		{
			Sheet:     "Sheet1",
			Address:   "A1",
			Row:       1,
			Col:       1,
			Character: &nameText,
			DataType:  "character",
		},
		{
			Sheet:     "Sheet1",
			Address:   "A2",
			Row:       2,
			Col:       1,
			Character: &codeText,
			DataType:  "character",
		},
		{
			Sheet:     "Sheet1",
			Address:   "A3",
			Row:       3,
			Col:       1,
			Character: &fixedText,
			DataType:  "character",
		},
		{
			Sheet:    "Sheet1",
			Address:  "B3",
			Row:      3,
			Col:      2,
			Numeric:  &fixedNumber,
			DataType: "numeric",
		},
	}
	textCells := textCellIndex(cells)
	tests := []struct {
		name    string
		locator FieldLocator
		want    string
		found   bool
	}{
		{
			name: "label value uses label priority",
			locator: FieldLocator{
				Kind:   "label_value",
				Labels: FlexStrings{"名字", "姓名"},
			},
			want:  "李四",
			found: true,
		},
		{
			name: "regex group",
			locator: FieldLocator{
				Kind:    "regex_match",
				Pattern: `code ([A-Z]+-\d+)`,
				Group:   1,
			},
			want:  "ABC-123",
			found: true,
		},
		{
			name: "text contains",
			locator: FieldLocator{
				Kind:  "text_contains",
				Value: "固定",
			},
			want:  "固定值",
			found: true,
		},
		{
			name: "fixed numeric cell",
			locator: FieldLocator{
				Kind:    "fixed_cell",
				Address: "B3",
			},
			want:  "7.5",
			found: true,
		},
		{
			name: "file name stem",
			locator: FieldLocator{
				Kind: "file_name_stem",
			},
			want:  "report.final",
			found: true,
		},
		{
			name: "missing label",
			locator: FieldLocator{
				Kind:  "label_value",
				Label: "不存在",
			},
			found: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			value, found, err := resolveFieldLocator(
				textCells,
				cells,
				test.locator,
				"/tmp/report.final.xlsx",
			)
			if err != nil {
				t.Fatal(err)
			}
			if found != test.found {
				t.Fatalf("found = %t, want %t", found, test.found)
			}
			if found && value.String() != test.want {
				t.Fatalf("value = %q, want %q", value.String(), test.want)
			}
		})
	}
}

func TestResolveAnchorOccurrenceAndRegex(t *testing.T) {
	t.Parallel()
	first := "Total"
	regexText := "Quarter 2026 Q2"
	cells := []Cell{
		{Address: "A1", Row: 1, Col: 1, Character: &regexText, DataType: "character"},
		{Address: "A3", Row: 3, Col: 1, Character: &first, DataType: "character"},
		{Address: "A5", Row: 5, Col: 1, Character: &first, DataType: "character"},
	}
	textCells := textCellIndex(cells)
	firstHit, err := resolveAnchor(textCells, AnchorConfig{
		Kind:       "text_equals",
		Value:      "Total",
		Occurrence: "first",
	})
	if err != nil {
		t.Fatal(err)
	}
	if firstHit == nil || firstHit.Cell.Row != 3 {
		t.Fatalf("first hit = %#v", firstHit)
	}
	lastHit, err := resolveAnchor(textCells, AnchorConfig{
		Kind:       "text_equals",
		Values:     FlexStrings{"Total"},
		Occurrence: "last",
	})
	if err != nil {
		t.Fatal(err)
	}
	if lastHit == nil || lastHit.Cell.Row != 5 {
		t.Fatalf("last hit = %#v", lastHit)
	}
	regexHit, err := resolveAnchor(textCells, AnchorConfig{
		Kind:    "regex",
		Pattern: `Q\d+`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if regexHit == nil || regexHit.Cell.Address != "A1" {
		t.Fatalf("regex hit = %#v", regexHit)
	}
	if _, err := resolveAnchor(textCells, AnchorConfig{
		Kind:    "regex",
		Pattern: `[`,
	}); err == nil {
		t.Fatal("expected invalid regex to fail")
	}
}
