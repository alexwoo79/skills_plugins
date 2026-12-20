package excelconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractWorkbookPerformanceConfig(t *testing.T) {
	t.Parallel()
	config, err := ReadConfig(filepath.Join("..", "..", "assets", "performance-responsibility.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "绩效责任书_示例.xlsx")
	createPerformanceWorkbook(t, path)

	record, err := ExtractWorkbook(path, config)
	if err != nil {
		t.Fatal(err)
	}
	wantColumns := []string{
		"文件名",
		"考核季度",
		"部门",
		"姓名",
		"岗位",
		"计算总分",
		"原表总分",
		"总分一致",
		"检查结果",
		"检查说明",
	}
	if strings.Join(record.Columns, "|") != strings.Join(wantColumns, "|") {
		t.Fatalf("columns = %#v, want %#v", record.Columns, wantColumns)
	}
	assertTextRecordValue(t, record, "文件名", "绩效责任书_示例.xlsx")
	assertTextRecordValue(t, record, "考核季度", "2026年第2季度")
	assertTextRecordValue(t, record, "部门", "研发部")
	assertTextRecordValue(t, record, "姓名", "张三")
	assertTextRecordValue(t, record, "岗位", "架构师")
	assertNumericRecordValue(t, record, "计算总分", 50)
	assertNumericRecordValue(t, record, "原表总分", 50.02)
	assertTextRecordValue(t, record, "总分一致", "是")
	assertTextRecordValue(t, record, "检查结果", "检查通过")
	assertTextRecordValue(t, record, "检查说明", "无")
	failed, err := FailedCount([]OutputRecord{record}, config)
	if err != nil {
		t.Fatal(err)
	}
	if failed != 0 {
		t.Fatalf("failed count = %d, want 0", failed)
	}
}

func TestExtractWorkbookSmartDesignConfig(t *testing.T) {
	t.Parallel()
	config, err := ReadConfig(filepath.Join("..", "..", "assets", "smart-design-quote-validation.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "报价样例.xlsx")
	createSmartDesignWorkbook(t, path)

	record, err := ExtractWorkbook(path, config)
	if err != nil {
		t.Fatal(err)
	}
	assertTextRecordValue(t, record, "单位名称", "报价样例")
	assertTextRecordValue(t, record, "清单标题", "智慧设计报价清单")
	assertTextRecordValue(t, record, "服务范围", "建筑方案")
	assertNumericRecordValue(t, record, "含税总金额（计算）", 1600)
	assertNumericRecordValue(t, record, "含税总金额（原表）", 1600)
	assertNumericRecordValue(t, record, "税率", 0.1)
	assertNumericRecordValue(t, record, "不含税总价（计算）", 1600/1.1)
	assertNumericRecordValue(t, record, "不含税总价（原表）", 1454.55)
	assertTextRecordValue(t, record, "含税设计单价未超限", "否")
	assertTextRecordValue(t, record, "超限行", "7")
	assertTextRecordValue(t, record, "小计全部正确", "是")
	assertTextRecordValue(t, record, "小计错误行", "无")
	assertTextRecordValue(t, record, "含税总金额一致", "是")
	assertTextRecordValue(t, record, "税率已填写", "是")
	assertTextRecordValue(t, record, "税率合理", "是")
	assertTextRecordValue(t, record, "不含税总价一致", "是")
	assertTextRecordValue(t, record, "检查结果", "检查未通过")
	note, _ := record.Value("检查说明")
	if !strings.Contains(note.String(), "含税设计单价限价检查未通过") ||
		!strings.Contains(note.String(), "7") {
		t.Fatalf("note = %q", note.String())
	}
	for _, omitted := range []string{
		"unit_price_within_limit_violation_count",
		"subtotal_correct_violation_count",
	} {
		if _, ok := record.Value(omitted); ok {
			t.Fatalf("omitted column %q is still present", omitted)
		}
	}
	failed, err := FailedCount([]OutputRecord{record}, config)
	if err != nil {
		t.Fatal(err)
	}
	if failed != 1 {
		t.Fatalf("failed count = %d, want 1", failed)
	}
}

func TestExtractWorkbookIncludesDiagnosticsWhenEnabled(t *testing.T) {
	t.Parallel()
	config, err := ReadConfig(filepath.Join("..", "..", "assets", "performance-responsibility.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	config.Output.IncludeDiagnostics = ptr(true)
	path := filepath.Join(t.TempDir(), "diagnostics.xlsx")
	createPerformanceWorkbook(t, path)

	record, err := ExtractWorkbook(path, config)
	if err != nil {
		t.Fatal(err)
	}
	diagnosticsValue, ok := record.Value("诊断信息")
	if !ok {
		t.Fatal("diagnostics column is missing")
	}
	var diagnostics map[string]any
	if err := json.Unmarshal([]byte(diagnosticsValue.String()), &diagnostics); err != nil {
		t.Fatalf("diagnostics JSON: %v", err)
	}
	for _, key := range []string{"anchors", "tables", "row_checks"} {
		if _, exists := diagnostics[key]; !exists {
			t.Fatalf("diagnostics does not contain %q: %#v", key, diagnostics)
		}
	}
}

func TestProcessWorkbookBuildsFailureRecord(t *testing.T) {
	t.Parallel()
	config, err := ReadConfig(filepath.Join("..", "..", "assets", "performance-responsibility.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "broken.xlsx")
	if err := os.WriteFile(path, []byte("not an xlsx file"), 0o644); err != nil {
		t.Fatal(err)
	}

	record := ProcessWorkbook(path, config)
	assertTextRecordValue(t, record, "文件名", "broken.xlsx")
	assertTextRecordValue(t, record, "检查结果", "读取异常")
	note, _ := record.Value("检查说明")
	if !strings.HasPrefix(note.String(), "文件读取失败：") {
		t.Fatalf("note = %q", note.String())
	}
	assertTextRecordValue(t, record, "总分一致", "否")
	failed, err := FailedCount([]OutputRecord{record}, config)
	if err != nil {
		t.Fatal(err)
	}
	if failed != 1 {
		t.Fatalf("failed count = %d, want 1", failed)
	}
}

func assertTextRecordValue(t *testing.T, record OutputRecord, column string, want string) {
	t.Helper()
	value, ok := record.Value(column)
	if !ok {
		t.Fatalf("column %q is missing", column)
	}
	if value.String() != want {
		t.Fatalf("%s = %q, want %q", column, value.String(), want)
	}
}

func assertNumericRecordValue(t *testing.T, record OutputRecord, column string, want float64) {
	t.Helper()
	value, ok := record.Value(column)
	if !ok {
		t.Fatalf("column %q is missing", column)
	}
	got, numeric := value.AsNumber()
	if !numeric {
		t.Fatalf("%s = %q is not numeric", column, value.String())
	}
	if diff := got - want; diff > 1e-6 || diff < -1e-6 {
		t.Fatalf("%s = %v, want %v", column, got, want)
	}
}
