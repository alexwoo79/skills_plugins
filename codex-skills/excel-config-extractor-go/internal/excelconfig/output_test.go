package excelconfig

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestFinalizeOutputRecordAppliesOmitLabelsBooleansAndEmptyText(t *testing.T) {
	t.Parallel()
	config := &Config{
		Output: OutputConfig{
			EmptyText: ptr("无"),
			OmitColumns: FlexStrings{
				"debug",
			},
			Labels: OrderedMap[string]{
				Keys: []string{"name", "status"},
				Values: map[string]string{
					"name":   "名称",
					"status": "结果",
				},
			},
			BooleanLabels: map[string]string{
				"true":  "是",
				"false": "否",
			},
		},
	}
	raw := newRawRecord()
	raw.set("name", TextValue(""))
	raw.set("debug", TextValue("hidden"))
	raw.set("passed", BoolValue(false))
	raw.set("status", TextValue("通过"))
	record := finalizeOutputRecord(raw, config)
	if strings.Join(record.Columns, "|") != "名称|passed|结果" {
		t.Fatalf("columns = %#v", record.Columns)
	}
	if value, _ := record.Value("名称"); value.String() != "无" {
		t.Fatalf("名称 = %q", value.String())
	}
	if value, _ := record.Value("passed"); value.String() != "否" {
		t.Fatalf("passed = %q", value.String())
	}
}

func TestWriteXLSXRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "result.xlsx")
	records := []OutputRecord{
		{
			Columns: []string{"文件名", "数量", "通过"},
			Values:  []Value{TextValue("a.xlsx"), NumberValue(12.5), TextValue("是")},
		},
		{
			Columns: []string{"文件名", "数量", "通过"},
			Values:  []Value{TextValue("b.xlsx"), NullValue(), TextValue("否")},
		},
	}
	if err := WriteXLSX(path, records); err != nil {
		t.Fatal(err)
	}
	file, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	rows, err := file.GetRows("Results")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 ||
		strings.Join(rows[0], "|") != "文件名|数量|通过" ||
		rows[1][1] != "12.5" ||
		rows[2][1] != "" {
		t.Fatalf("rows = %#v", rows)
	}
}

func TestWriteInspectCSV(t *testing.T) {
	t.Parallel()
	character := "部门：研发部"
	numeric := 42.5
	var output bytes.Buffer
	err := WriteInspectCSV(&output, []Cell{
		{
			Sheet:     "Sheet1",
			Address:   "A1",
			Row:       1,
			Col:       1,
			Character: &character,
			DataType:  "character",
			Content:   character,
		},
		{
			Sheet:    "Sheet1",
			Address:  "B1",
			Row:      1,
			Col:      2,
			Numeric:  &numeric,
			DataType: "numeric",
			Content:  "42.5",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 3 ||
		!strings.HasPrefix(lines[0], "sheet,address,row,col,character,numeric") ||
		!strings.Contains(lines[1], "部门：研发部") ||
		!strings.Contains(lines[2], "42.5") {
		t.Fatalf("CSV = %q", output.String())
	}
}
