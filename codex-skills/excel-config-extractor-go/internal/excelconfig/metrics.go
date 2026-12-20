package excelconfig

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

type validationOutcome struct {
	Value bool
	Note  *string
}

func computeMetric(name string, metric MetricConfig, context *extractionContext) (Value, error) {
	switch metric.Kind {
	case "weighted_sum", "sum", "mean", "count", "first", "last":
		return computeTableMetric(name, metric, context)
	case "numeric_right_of_anchor":
		return computeAnchorMetric(name, metric, context)
	case "arithmetic":
		return computeArithmeticMetric(name, metric, context)
	default:
		return NullValue(), fmt.Errorf("不支持的指标类型：%s", metric.Kind)
	}
}

func computeTableMetric(
	name string,
	metric MetricConfig,
	context *extractionContext,
) (Value, error) {
	table, ok := context.tables[metric.Table]
	if !ok {
		return NullValue(), fmt.Errorf("指标 %s 引用的表尚未提取：%s", name, metric.Table)
	}
	if metric.Kind == "weighted_sum" {
		values, valuesOK := table.Columns[metric.ValueColumn]
		weights, weightsOK := table.Columns[metric.WeightColumn]
		if !valuesOK || !weightsOK {
			return NullValue(), fmt.Errorf("%s 的 value_column 或 weight_column 无效", name)
		}
		sum := 0.0
		validCount := 0
		for index := range values {
			if index >= len(weights) || values[index].IsNull() || weights[index].IsNull() {
				continue
			}
			valueNumber, valueOK := values[index].AsNumber()
			weightNumber, weightOK := weights[index].AsNumber()
			if !valueOK || !weightOK {
				return NullValue(), fmt.Errorf(
					"%s 的 value_column 或 weight_column 含非数值",
					name,
				)
			}
			sum += valueNumber * weightNumber
			validCount++
		}
		if validCount == 0 {
			return NullValue(), fmt.Errorf("%s 没有可计算的明细行", name)
		}
		return NumberValue(sum), nil
	}

	values, ok := table.Columns[metric.Column]
	if !ok {
		return NullValue(), fmt.Errorf("指标 %s 引用的 table 列不存在：%s", name, displayValue(metric.Column))
	}
	switch metric.Kind {
	case "count":
		count := 0
		for _, value := range values {
			if !value.IsNull() {
				count++
			}
		}
		return NumberValue(float64(count)), nil
	case "first":
		for _, value := range values {
			if !value.IsNull() {
				return value, nil
			}
		}
		return NullValue(), nil
	case "last":
		for index := len(values) - 1; index >= 0; index-- {
			if !values[index].IsNull() {
				return values[index], nil
			}
		}
		return NullValue(), nil
	case "sum", "mean":
		sum := 0.0
		count := 0
		for _, value := range values {
			if value.IsNull() {
				continue
			}
			number, ok := value.AsNumber()
			if !ok {
				return NullValue(), fmt.Errorf("指标 %s 的列 %s 含非数值", name, metric.Column)
			}
			sum += number
			count++
		}
		if metric.Kind == "sum" {
			return NumberValue(sum), nil
		}
		if count == 0 {
			return NullValue(), nil
		}
		return NumberValue(sum / float64(count)), nil
	default:
		return NullValue(), fmt.Errorf("不支持的指标类型：%s", metric.Kind)
	}
}

var numberInText = regexp.MustCompile(`-?\d+(?:\.\d+)?`)

func computeAnchorMetric(
	name string,
	metric MetricConfig,
	context *extractionContext,
) (Value, error) {
	anchor, ok := context.anchors[metric.Anchor]
	if !ok || anchor == nil {
		return NullValue(), fmt.Errorf("指标 %s 引用的 anchor 未找到：%s", name, metric.Anchor)
	}
	numericCells := make([]Cell, 0)
	for _, cell := range context.cells {
		if cell.Row == anchor.Cell.Row &&
			cell.Col > anchor.Cell.Col &&
			cell.DataType == "numeric" &&
			cell.Numeric != nil {
			numericCells = append(numericCells, cell)
		}
	}
	sort.SliceStable(numericCells, func(left, right int) bool {
		return numericCells[left].Col < numericCells[right].Col
	})
	if len(numericCells) > 0 {
		selected := numericCells[0]
		if metric.Choose == "last_right" {
			selected = numericCells[len(numericCells)-1]
		}
		return NumberValue(normalizePercent(*selected.Numeric, metric.Percent)), nil
	}

	textCells := make([]textCell, 0)
	for _, cell := range context.textCells {
		if cell.Cell.Row == anchor.Cell.Row && cell.Cell.Col > anchor.Cell.Col {
			textCells = append(textCells, cell)
		}
	}
	sort.SliceStable(textCells, func(left, right int) bool {
		return textCells[left].Cell.Col < textCells[right].Cell.Col
	})
	for _, cell := range textCells {
		match := numberInText.FindString(cell.Label)
		if match == "" {
			continue
		}
		number, err := parseFloat(match)
		if err != nil {
			continue
		}
		return NumberValue(normalizePercent(number, metric.Percent)), nil
	}
	if metric.AllowMissing {
		return NullValue(), nil
	}
	return NullValue(), fmt.Errorf("anchor %s 右侧未找到数字", metric.Anchor)
}

func computeArithmeticMetric(
	name string,
	metric MetricConfig,
	context *extractionContext,
) (Value, error) {
	left, leftOK := context.values[metric.Left]
	right, rightOK := context.values[metric.Right]
	leftNumber, leftNumeric := left.AsNumber()
	rightNumber, rightNumeric := right.AsNumber()
	if !leftOK || !rightOK || !leftNumeric || !rightNumeric {
		if metric.AllowMissing {
			return NullValue(), nil
		}
		return NullValue(), fmt.Errorf(
			"arithmetic 指标输入缺失：%s / %s",
			metric.Left,
			metric.Right,
		)
	}
	if metric.LeftAdd != nil {
		leftNumber += *metric.LeftAdd
	}
	if metric.RightAdd != nil {
		rightNumber += *metric.RightAdd
	}
	switch metric.Operation {
	case "add":
		return NumberValue(leftNumber + rightNumber), nil
	case "subtract":
		return NumberValue(leftNumber - rightNumber), nil
	case "multiply":
		return NumberValue(leftNumber * rightNumber), nil
	case "divide":
		if rightNumber == 0 {
			if metric.AllowMissing {
				return NullValue(), nil
			}
			return NullValue(), fmt.Errorf("arithmetic 指标除数为 0")
		}
		return NumberValue(leftNumber / rightNumber), nil
	default:
		return NullValue(), fmt.Errorf("不支持的 arithmetic.operation：%s", metric.Operation)
	}
}

func normalizePercent(value float64, mode string) float64 {
	switch mode {
	case "divide_100":
		return value / 100
	case "auto":
		if math.Abs(value) > 1 {
			return value / 100
		}
		return value
	default:
		return value
	}
}

func applyValidation(config ValidationConfig, values map[string]Value) validationOutcome {
	switch config.Kind {
	case "numeric_equal":
		leftLabel := defaultValue(config.LeftLabel, config.Left)
		rightLabel := defaultValue(config.RightLabel, config.Right)
		leftValue, leftOK := values[config.Left].AsNumber()
		rightValue, rightOK := values[config.Right].AsNumber()
		tolerance := 0.0
		if config.Tolerance != nil {
			tolerance = *config.Tolerance
		}
		if !leftOK || !rightOK {
			message := config.MissingMessage
			if message == "" {
				message = leftLabel + " 或 " + rightLabel + " 缺失，无法比较"
			}
			return validationOutcome{Value: false, Note: &message}
		}
		passed := math.Abs(leftValue-rightValue) <= tolerance
		if passed {
			return validationOutcome{Value: true}
		}
		message := fmt.Sprintf(
			"%s=%s，%s=%s，差值=%s",
			leftLabel,
			formatNumber(leftValue),
			rightLabel,
			formatNumber(rightValue),
			formatNumber(leftValue-rightValue),
		)
		return validationOutcome{Value: false, Note: &message}
	case "numeric_range":
		valueLabel := defaultValue(config.Label, config.Value)
		number, ok := values[config.Value].AsNumber()
		minimum := math.Inf(-1)
		maximum := math.Inf(1)
		if config.Min != nil {
			minimum = *config.Min
		}
		if config.Max != nil {
			maximum = *config.Max
		}
		if !ok {
			if config.SkipIfMissing {
				return validationOutcome{Value: false}
			}
			message := config.MissingMessage
			if message == "" {
				message = valueLabel + " 缺失，无法检查数值范围"
			}
			return validationOutcome{Value: false, Note: &message}
		}
		passed := number >= minimum && number <= maximum
		if passed {
			return validationOutcome{Value: true}
		}
		message := fmt.Sprintf(
			"%s=%s，不在 [%s, %s] 范围内",
			valueLabel,
			formatNumber(number),
			formatNumber(minimum),
			formatNumber(maximum),
		)
		return validationOutcome{Value: false, Note: &message}
	case "required":
		missingLabels := make([]string, 0)
		for _, name := range config.Fields {
			value, ok := values[name]
			missing := !ok || value.IsNull() || (value.kind == ValueText && value.text == "")
			if missing {
				label := config.FieldLabels[name]
				if label == "" {
					label = name
				}
				missingLabels = append(missingLabels, label)
			}
		}
		if len(missingLabels) == 0 {
			return validationOutcome{Value: true}
		}
		message := config.MissingMessage
		if message == "" {
			message = "必填字段未填写：" + strings.Join(missingLabels, "、")
		}
		return validationOutcome{Value: false, Note: &message}
	default:
		message := fmt.Sprintf("不支持的校验类型：%s", config.Kind)
		return validationOutcome{Value: false, Note: &message}
	}
}
