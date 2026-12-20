# Go + excelize 与 R 实现对比分析

## 结论

Go 实现适合作为长期默认引擎：它保留了原 `excel-config-extractor` 的声明式
YAML 契约和核心能力，同时消除了 `Rscript` 与 8 个 R 包的运行时依赖，并复用
`excelize`、Cobra、Go 测试与现有项目的跨平台发布体系。

R 实现仍适合作为迁移期的对照基准，尤其是验证 `tidyxl` 的原始单元格语义、
公式缓存值、日期格式和极端不规则工作簿。当前 Go 版本已实现功能对标，但在
扩大生产范围前，建议继续用真实业务工作簿做双引擎差分。

## 功能对标矩阵

| 能力 | R 实现 | Go 实现 | 状态 |
| --- | --- | --- | --- |
| YAML `schema_version: 1` | `yaml` | `gopkg.in/yaml.v3` | 已对标 |
| `inspect` 单元格清单 | `tidyxl` | `excelize` 归一化 Cell | 已对标 |
| 字段定位 5 种 | `label_value`、`regex_match`、`text_contains`、`fixed_cell`、`file_name_stem` | 同左 | 已对标 |
| Anchor 3 种 | `text_contains`、`text_equals`、`regex` | 同左 | 已对标 |
| 表格列定位 4 种 | `header`、`numeric_left_of`、`numeric_right_of`、`fixed_column` | 同左 | 已对标 |
| 按 Excel 行号 join 与 fill-down | 支持 | 支持 | 已对标 |
| 指标 8 种 | `weighted_sum`、`sum`、`mean`、`count`、`first`、`last`、`numeric_right_of_anchor`、`arithmetic` | 同左 | 已对标 |
| 校验 3 种 | `numeric_equal`、`numeric_range`、`required` | 同左 | 已对标 |
| 行级检查 5 种运算、6 种比较符 | 支持 | 支持 | 已对标 |
| 输出标签、布尔标签、空值文本、省略列 | 支持 | 支持 | 已对标 |
| diagnostics JSON | `jsonlite` | `encoding/json` | 内容对标，键顺序可能不同 |
| `--strict` 失败退出码 `2` | 支持 | 支持 | 已对标 |
| 批量文件匹配、排除、递归、limit | 支持 | 支持 | 已对标 |
| 运行依赖 | R + 8 个 R 包 | Go 单文件二进制或 `go run` | Go 优势明显 |
| 任意公式计算 | 不执行，只读缓存值 | 不执行，只读缓存值 | 语义一致 |

## 架构与工程差异

### 1. 分发与运行环境

R 版本要求用户安装 `Rscript` 以及 `tidyxl`、`dplyr`、`tidyr`、
`stringr`、`tibble`、`jsonlite`、`writexl`、`yaml`。在 Windows、
受限电脑和 Agent 运行环境中，安装和排错成本较高。

Go 版本是独立模块，可以执行 `go run ./cmd/excel-config-extractor`，也可以
构建成 `excel-config-extractor` 单文件二进制。它不再要求用户安装 R，
CI 只需要 Go。

### 2. Excel 单元格语义

`tidyxl` 提供较底层的原始单元格模型；Go 版本通过 `excelize` 读取行、单元格
类型、公式、格式化值和样式，并归一化为统一的 `Cell`：

- 数字、文本、逻辑值、日期、错误值和空值显式分类。
- 公式只读取 Excel 缓存结果；没有缓存结果时保持缺失，不计算任意公式。
- 日期通过单元格类型与数字格式识别。
- `excelize` 可能把合并区域的值暴露到区域内的多个单元格；Go 引擎会屏蔽
  非左上角单元格，使合并区域与 `tidyxl` 一样保持稀疏，再由 `fill_down`
  显式向下填充，避免污染相对数字列检测。

这部分是迁移中风险最高的区域，应用真实工作簿和 R 对照结果验证，而不是只靠
单元测试判断。

### 3. 正则表达式

R 版本使用 `stringr`/ICU 风格正则；Go 使用 RE2 正则。现有资产配置中的
`\.xlsx$`、`^~\$`、`^\.~`、`\d{4}` 等模式完全兼容，但后向引用、环视等
PCRE 特性不属于 RE2 能力范围。迁移新配置时应先运行 `validate` 和
`extract --limit 1`。

### 4. CLI 与自动化

Go CLI 提供三个子命令：

```text
excel-config-extractor inspect <workbook.xlsx>
excel-config-extractor validate <config.yaml>
excel-config-extractor extract --config <config.yaml> --input <file-or-folder> --output <result.xlsx>
```

退出码：

- `0`：成功，或非 strict 模式下完成提取。
- `1`：配置、读取或运行时错误。
- `2`：参数用法错误，或 `--strict` 下存在未通过记录。

结果摘要与诊断写入 stderr；`inspect` 未指定 `--output` 时，CSV 写入 stdout，
方便管道处理。

### 5. 输出一致性

Go 版本保持原输出列顺序：`file_name`、fields、metrics、row checks、
validations、`status`、`note`，以及启用时的 `diagnostics`。

有意采用的两项一致性改进：

- `output.include_diagnostics: false` 时，成功和失败记录都不输出 diagnostics 列，
  避免 R 版在混合成功/失败批次中因 `bind_rows` 产生不稳定列。
- 失败记录中的 validation 输出名默认使用 validation 名称，避免多个未显式设置
  `output` 的校验产生重复列。

### 6. 当前验证状态

Go 模块测试覆盖：

- 两套现有资产 YAML 的加载与配置校验。
- `performance-responsibility.yaml` 与 `smart-design-quote-validation.yaml`
  的端到端工作簿提取。
- 字段定位、Anchor、指标、校验、行级检查、文件扫描、CSV 输出和 XLSX 回读。
- `--strict` 成功与失败退出码、失败记录和 diagnostics JSON。

当前语句覆盖率：核心引擎 76.3%，CLI 73.8%。

当前环境没有安装 `tidyxl`，因此 R 侧尚未做运行时自动差分；这是继续扩大生产
使用前应补上的最后一道验证。
