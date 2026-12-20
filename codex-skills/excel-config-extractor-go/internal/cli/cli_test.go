package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestValidateCommand(t *testing.T) {
	t.Parallel()
	configPath := filepath.Join("..", "..", "assets", "performance-responsibility.yaml")
	var stdout, stderr bytes.Buffer
	code := Run([]string{"validate", configPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "配置校验通过：绩效责任书校验结果") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestValidateCommandReturnsOneForInvalidConfig(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "invalid.yaml")
	if err := os.WriteFile(path, []byte("schema_version: 2\nname: bad\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Run([]string{"validate", path}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "配置校验失败") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestInspectCommand(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "inspect.xlsx")
	createCLIWorkbook(t, path, map[string]any{
		"A1": "部门：研发部",
		"A2": 42.5,
		"A3": "其他",
	})
	var stdout, stderr bytes.Buffer
	code := Run([]string{"inspect", path, "--max-row", "2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "sheet,address,row,col,character,numeric") ||
		!strings.Contains(output, "部门：研发部") ||
		!strings.Contains(output, "42.5") ||
		strings.Contains(output, "其他") {
		t.Fatalf("inspect output = %q", output)
	}
}

func TestExtractCommandPassesStrictCheck(t *testing.T) {
	t.Parallel()
	configPath := filepath.Join("..", "..", "assets", "performance-responsibility.yaml")
	inputPath := filepath.Join(t.TempDir(), "绩效责任书.xlsx")
	createCLIWorkbook(t, inputPath, performanceCells())
	outputPath := filepath.Join(t.TempDir(), "result.xlsx")

	var stdout, stderr bytes.Buffer
	code := Run(
		[]string{"extract", configPath, inputPath, outputPath, "--strict"},
		&stdout,
		&stderr,
	)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "未通过：0") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	rows := readOutputWorkbook(t, outputPath)
	if len(rows) != 2 || !containsString(rows[1], "检查通过") {
		t.Fatalf("output rows = %#v", rows)
	}
}

func TestExtractCommandStrictFailureReturnsTwo(t *testing.T) {
	t.Parallel()
	configPath := filepath.Join("..", "..", "assets", "smart-design-quote-validation.yaml")
	inputPath := filepath.Join(t.TempDir(), "报价.xlsx")
	createCLIWorkbook(t, inputPath, smartDesignCells())
	outputPath := filepath.Join(t.TempDir(), "result.xlsx")

	var stdout, stderr bytes.Buffer
	code := Run(
		[]string{"extract", "--config", configPath, "--input", inputPath, "--output", outputPath, "--strict"},
		&stdout,
		&stderr,
	)
	if code != 2 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "未通过：1") ||
		!strings.Contains(stderr.String(), "含税设计单价限价检查") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if info, err := os.Stat(outputPath); err != nil || info.Size() == 0 {
		t.Fatalf("output file was not produced: %v", err)
	}
}

func TestUsageErrorReturnsTwo(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := Run([]string{"inspect"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "accepts 1 arg") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func createCLIWorkbook(t *testing.T, path string, cells map[string]any) {
	t.Helper()
	file := excelize.NewFile()
	for cell, value := range cells {
		if err := file.SetCellValue("Sheet1", cell, value); err != nil {
			t.Fatalf("SetCellValue(%s): %v", cell, err)
		}
	}
	if err := file.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func performanceCells() map[string]any {
	return map[string]any{
		"A1":  "2026 年第 2 季度",
		"A2":  "部门：研发部",
		"A3":  "姓名：张三",
		"A4":  "岗位：架构师",
		"A5":  "权重",
		"B5":  "得分",
		"A6":  0.5,
		"B6":  40,
		"B7":  30,
		"A8":  0.5,
		"B8":  30,
		"A10": "分数总计：",
		"B10": 50.02,
	}
}

func smartDesignCells() map[string]any {
	return map[string]any{
		"A1":  "智慧设计报价清单",
		"A2":  "建筑方案",
		"A5":  "产品系列",
		"B5":  "模拟设计面积",
		"C5":  "含税设计单价",
		"D5":  "限价",
		"E5":  "小计",
		"A6":  "产品A",
		"B6":  100,
		"C6":  10,
		"D6":  12,
		"E6":  1000,
		"A7":  "产品B",
		"B7":  50,
		"C7":  12,
		"D7":  10,
		"E7":  600,
		"A10": "含税总计金额",
		"B10": 1600,
		"A11": "税率",
		"B11": 0.1,
		"A12": "不含税总计",
		"B12": 1454.55,
	}
}

func readOutputWorkbook(t *testing.T, path string) [][]string {
	t.Helper()
	file, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	rows, err := file.GetRows("Results")
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
