package excelconfig

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestReadWorkbookClassifiesCells(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "cells.xlsx")
	file := excelize.NewFile()
	sheet := "Sheet1"
	mustSetCell(t, file, sheet, "A1", "部门：研发部")
	mustSetCell(t, file, sheet, "B1", 42.5)
	mustSetCell(t, file, sheet, "C1", true)
	mustSetCell(t, file, sheet, "D1", 46000)
	dateStyle, err := file.NewStyle(&excelize.Style{CustomNumFmt: ptr("yyyy-mm-dd")})
	if err != nil {
		t.Fatal(err)
	}
	if err := file.SetCellStyle(sheet, "D1", "D1", dateStyle); err != nil {
		t.Fatal(err)
	}
	if err := file.SetCellFormula(sheet, "E1", "B1*2"); err != nil {
		t.Fatal(err)
	}
	mustSetCell(t, file, sheet, "A3", 0)
	if err := file.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	cells, err := ReadWorkbook(path, SheetSelector{Index: 1})
	if err != nil {
		t.Fatal(err)
	}
	byAddress := make(map[string]Cell, len(cells))
	for _, cell := range cells {
		byAddress[cell.Address] = cell
	}
	if cell := byAddress["A1"]; cell.Character == nil || *cell.Character != "部门：研发部" {
		t.Fatalf("A1 = %#v", cell)
	}
	if cell := byAddress["B1"]; cell.Numeric == nil || *cell.Numeric != 42.5 {
		t.Fatalf("B1 = %#v", cell)
	}
	if cell := byAddress["C1"]; cell.Logical == nil || !*cell.Logical {
		t.Fatalf("C1 = %#v", cell)
	}
	if cell := byAddress["D1"]; cell.DataType != "date" || cell.Date == nil {
		t.Fatalf("D1 = %#v", cell)
	}
	if cell := byAddress["E1"]; cell.Formula != "B1*2" || cell.DataType != "blank" {
		t.Fatalf("E1 = %#v", cell)
	}
	if cell := byAddress["A3"]; cell.Numeric == nil || *cell.Numeric != 0 {
		t.Fatalf("A3 = %#v", cell)
	}
}

func TestInspectWorkbookFiltersByRowAndText(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "inspect.xlsx")
	file := excelize.NewFile()
	mustSetCell(t, file, "Sheet1", "A1", "alpha")
	mustSetCell(t, file, "Sheet1", "A2", "beta")
	mustSetCell(t, file, "Sheet1", "B2", 10)
	mustSetCell(t, file, "Sheet1", "A3", "alphabet")
	if err := file.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	cells, err := InspectWorkbook(path, SheetSelector{}, "alpha", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(cells) != 1 || cells[0].Address != "A1" {
		t.Fatalf("filtered cells = %#v", cells)
	}
	all, err := InspectWorkbook(path, SheetSelector{}, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("inspect all cells = %#v", all)
	}
}

func TestReadWorkbookMergedRangeKeepsValueAtOrigin(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "merged.xlsx")
	file := excelize.NewFile()
	mustSetCell(t, file, "Sheet1", "A6", 0.5)
	if err := file.MergeCell("Sheet1", "A6", "A7"); err != nil {
		t.Fatal(err)
	}
	mustSetCell(t, file, "Sheet1", "B6", 40)
	mustSetCell(t, file, "Sheet1", "B7", 30)
	saveWorkbook(t, file, path)

	cells, err := ReadWorkbook(path, SheetSelector{Index: 1})
	if err != nil {
		t.Fatal(err)
	}
	byAddress := make(map[string]Cell, len(cells))
	for _, cell := range cells {
		byAddress[cell.Address] = cell
	}
	if cell := byAddress["A6"]; cell.Numeric == nil || *cell.Numeric != 0.5 {
		t.Fatalf("A6 = %#v", cell)
	}
	if cell, exists := byAddress["A7"]; exists && !cell.IsBlank() {
		t.Fatalf("A7 should stay sparse for fill_down parity, got %#v", cell)
	}
}

func createPerformanceWorkbook(t *testing.T, path string) {
	t.Helper()
	file := excelize.NewFile()
	sheet := "Sheet1"
	mustSetCell(t, file, sheet, "A1", "2026 年第 2 季度")
	mustSetCell(t, file, sheet, "A2", "部门：研发部")
	mustSetCell(t, file, sheet, "A3", "姓名：张三")
	mustSetCell(t, file, sheet, "A4", "岗位：架构师")
	mustSetCell(t, file, sheet, "A5", "权重")
	mustSetCell(t, file, sheet, "B5", "得分")
	mustSetCell(t, file, sheet, "A6", 0.5)
	mustSetCell(t, file, sheet, "B6", 40)
	mustSetCell(t, file, sheet, "B7", 30)
	mustSetCell(t, file, sheet, "A8", 0.5)
	mustSetCell(t, file, sheet, "B8", 30)
	mustSetCell(t, file, sheet, "A10", "分数总计：")
	mustSetCell(t, file, sheet, "B10", 50.02)
	saveWorkbook(t, file, path)
}

func createSmartDesignWorkbook(t *testing.T, path string) {
	t.Helper()
	file := excelize.NewFile()
	sheet := "Sheet1"
	mustSetCell(t, file, sheet, "A1", "智慧设计报价清单")
	mustSetCell(t, file, sheet, "A2", "建筑方案")
	mustSetCell(t, file, sheet, "A5", "产品系列")
	mustSetCell(t, file, sheet, "B5", "模拟设计面积")
	mustSetCell(t, file, sheet, "C5", "含税设计单价")
	mustSetCell(t, file, sheet, "D5", "限价")
	mustSetCell(t, file, sheet, "E5", "小计")
	mustSetCell(t, file, sheet, "A6", "产品A")
	mustSetCell(t, file, sheet, "B6", 100)
	mustSetCell(t, file, sheet, "C6", 10)
	mustSetCell(t, file, sheet, "D6", 12)
	mustSetCell(t, file, sheet, "E6", 1000)
	mustSetCell(t, file, sheet, "A7", "产品B")
	mustSetCell(t, file, sheet, "B7", 50)
	mustSetCell(t, file, sheet, "C7", 12)
	mustSetCell(t, file, sheet, "D7", 10)
	mustSetCell(t, file, sheet, "E7", 600)
	mustSetCell(t, file, sheet, "A10", "含税总计金额")
	mustSetCell(t, file, sheet, "B10", 1600)
	mustSetCell(t, file, sheet, "A11", "税率")
	mustSetCell(t, file, sheet, "B11", 0.1)
	mustSetCell(t, file, sheet, "A12", "不含税总计")
	mustSetCell(t, file, sheet, "B12", 1454.55)
	saveWorkbook(t, file, path)
}

func mustSetCell(
	t *testing.T,
	file *excelize.File,
	sheet string,
	cell string,
	value any,
) {
	t.Helper()
	if err := file.SetCellValue(sheet, cell, value); err != nil {
		t.Fatalf("SetCellValue(%s) error = %v", cell, err)
	}
}

func saveWorkbook(t *testing.T, file *excelize.File, path string) {
	t.Helper()
	if err := file.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](value T) *T {
	return &value
}

func assertNear(t *testing.T, value Value, expected float64) {
	t.Helper()
	number, ok := value.AsNumber()
	if !ok || math.Abs(number-expected) > 1e-9 {
		t.Fatalf("value %s = %v (ok=%t), want %v", value.String(), number, ok, expected)
	}
}
