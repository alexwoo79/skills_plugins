package excelconfig

import (
	"fmt"
	"math"
	"strings"
)

type rowCheckOutcome struct {
	Passed         bool
	ViolationCount int
	ViolatingRows  []int
	Enforce        bool
}

func runRowCheck(check RowCheckConfig, table *tableData) (rowCheckOutcome, error) {
	left, err := evaluateRowSide(table, check.Left)
	if err != nil {
		return rowCheckOutcome{}, err
	}
	right, err := evaluateRowSide(table, check.Right)
	if err != nil {
		return rowCheckOutcome{}, err
	}
	tolerance := 0.0
	if check.Tolerance != nil {
		tolerance = *check.Tolerance
	}
	passed := make([]bool, len(table.Rows))
	violating := make([]int, 0)
	for index, row := range table.Rows {
		leftValue := left[index]
		rightValue := right[index]
		rowPassed := false
		if !math.IsNaN(leftValue) && !math.IsNaN(rightValue) {
			switch check.Comparator {
			case "equal":
				rowPassed = math.Abs(leftValue-rightValue) <= tolerance
			case "not_equal":
				rowPassed = math.Abs(leftValue-rightValue) > tolerance
			case "less_than":
				rowPassed = leftValue < rightValue-tolerance
			case "less_or_equal":
				rowPassed = leftValue <= rightValue+tolerance
			case "greater_than":
				rowPassed = leftValue > rightValue+tolerance
			case "greater_or_equal":
				rowPassed = leftValue >= rightValue-tolerance
			default:
				return rowCheckOutcome{}, fmt.Errorf("不支持的 comparator：%s", check.Comparator)
			}
		}
		passed[index] = rowPassed
		if !rowPassed {
			violating = append(violating, row)
		}
	}
	allPassed := true
	for _, value := range passed {
		if !value {
			allPassed = false
			break
		}
	}
	enforce := true
	if check.Enforce != nil {
		enforce = *check.Enforce
	}
	return rowCheckOutcome{
		Passed:         allPassed,
		ViolationCount: len(violating),
		ViolatingRows:  violating,
		Enforce:        enforce,
	}, nil
}

func evaluateRowSide(table *tableData, side RowSide) ([]float64, error) {
	if len(side.Columns) == 0 {
		return nil, fmt.Errorf("row side columns 不能为空")
	}
	columns := make([][]Value, len(side.Columns))
	for index, column := range side.Columns {
		values, ok := table.Columns[column]
		if !ok {
			return nil, fmt.Errorf("row check 引用了不存在的列：%s", column)
		}
		columns[index] = values
	}
	count := len(table.Rows)
	if side.Operation == "identity" {
		if len(columns) != 1 {
			return nil, fmt.Errorf("identity 只能指定一个列")
		}
		result := make([]float64, count)
		for row := 0; row < count; row++ {
			value, ok := columns[0][row].AsNumber()
			if !ok {
				result[row] = math.NaN()
			} else {
				result[row] = value
			}
		}
		return result, nil
	}
	result := make([]float64, count)
	for row := 0; row < count; row++ {
		numbers := make([]float64, len(columns))
		valid := true
		for index := range columns {
			value, ok := columns[index][row].AsNumber()
			if !ok {
				valid = false
				break
			}
			numbers[index] = value
		}
		if !valid {
			result[row] = math.NaN()
			continue
		}
		switch side.Operation {
		case "sum":
			total := 0.0
			for _, value := range numbers {
				total += value
			}
			result[row] = total
		case "multiply":
			product := 1.0
			for _, value := range numbers {
				product *= value
			}
			result[row] = product
		case "subtract":
			if len(numbers) < 2 {
				return nil, fmt.Errorf("subtract 至少需要两列")
			}
			total := 0.0
			for _, value := range numbers[1:] {
				total += value
			}
			result[row] = numbers[0] - total
		case "divide":
			if len(numbers) != 2 {
				return nil, fmt.Errorf("divide 必须恰好指定两列")
			}
			result[row] = numbers[0] / numbers[1]
		default:
			return nil, fmt.Errorf("不支持的 row check 操作：%s", side.Operation)
		}
	}
	return result, nil
}

func violatingRowsText(rows []int) string {
	if len(rows) == 0 {
		return ""
	}
	values := make([]string, len(rows))
	for index, row := range rows {
		values[index] = fmt.Sprintf("%d", row)
	}
	return strings.Join(values, ", ")
}
