# 复杂 Excel 专项分析

当工作簿不是单一整齐表格，而是多 sheet、合并表头、合并单元格、公式、配置映射、非规则
表单或一批同模板文件时使用本文件。

## 1. 仅在特定复杂 Excel 需求下调用专用 Skill

只有用户明确要求从复杂/不规则 Excel 中收集指定字段、批量检查同模板工作簿、执行行级
比对、合计校验或配置提取时，才调用 `excel-config-extractor`。它位于 DuckDB Report
仓库和发布包的 `skill/excel-config-extractor`，上游 `skills_plugins` 中对应
`codex-skills/excel-config-extractor`。

普通二维表、标准表头或只需常规导入的 `.xlsx`，优先使用 DuckDB、pandas 或 Polars，
不要因为文件是 Excel 就自动调用该专项 Skill。

调用该 Skill 时遵循：

1. 对一份代表性工作簿运行只读 cell 检查，确认 sheet、锚点、驱动列和业务字段；
2. 从匹配模板开始写或复制 YAML 配置，不把某个报价模板的字段当通用默认；
3. 用稳定标签、相对行列关系和 `fill_down` 处理合并/稀疏单元格；
4. 先校验配置，并用 `--limit 2` 做小样本烟雾测试；
5. 检查通过后再跑整批 `--strict`，如实报告通过、失败和工作簿原因。

该专用 skill 依赖 `Rscript`；macOS 不在 PATH 时可定位 R framework 内的 `Rscript`。
源工作簿保持只读，提取结果写入新的文件。

## 2. 没有专用 Skill 时的降级流程

### 先做结构探查

不要直接把第一个 sheet 当成数据表。先检查：

- 工作表列表、隐藏 sheet、尺寸、命名区域；
- 合并单元格及需要向下填充的标签；
- 表头行、单位行、说明行、汇总行和实际数据区；
- 公式与缓存值是否存在，尤其 `data_only` 读取得到空值的情况；
- 日期系统、百分比/千分位、文本数字、单位（元/万元、%、人/件）；
- 多文件是否使用同一模板，哪些字段是身份键。

R 可用 `tidyxl` 读取单元格级别位置、合并和格式，`readxl` 读取规则表格；Python 可用
`openpyxl` 检查结构/公式，用 `pandas` 处理规则二维表。已经解析为 CSV/Parquet 的大数据
再交给 Polars 或 DuckDB，不要假设列式表格库能自动解决非规则 Excel 结构。

## 3. 建模为原始层与语义层

建议先生成保留来源的原始长表：

```text
excel_cells_raw
  source_file, sheet, row_number, column_number, column_letter,
  coordinate, cell_value, value_type, formula, cached_value, is_merged
```

再由明确的 locator 规则转换为业务表：

```text
excel_<template>_records
```

每条记录至少保留 `source_file`、`sheet`、起始/结束行和模板版本。原始值与标准化值分开
保存，避免清洗后无法回查。

## 4. 必需校验

- 必填身份字段和关键列存在；
- 同一文件内业务键唯一，跨文件重复能被识别；
- 数值列没有混入文本，单位转换前后有记录；
- 源合计与重算合计一致，并设置业务容差；
- 跨 sheet 或跨表引用结果一致；
- 公式缓存缺失、合并填充歧义和未知模板显式失败，不猜测税率、单价、限额或缺失合计；
- 小样本和整批的行数、失败率、跳过文件可解释。

## 5. 进入 DuckDB 与报告

解析后的业务记录可写入工作区 DuckDB，作为 `analysis_input_*` 或来源表继续用 SQL 做
校验、穿透和更新比对。复杂配置提取结果仍以专用 skill 的 YAML 配置和输出契约为准；
不要把临时探查脚本直接升级成通用业务真值。

交付时报告：

1. 检查/处理的工作簿数量；
2. 成功与失败数量；
3. 每个失败文件的原因；
4. 结果文件，以及进入 DuckDB 后的表名和行数。
