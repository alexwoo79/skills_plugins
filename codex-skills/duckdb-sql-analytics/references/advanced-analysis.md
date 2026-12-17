# SQL-first 的 R/Python 高级分析

当 SQL 适合准备和审计数据，但任务需要统计建模、机器学习、复杂预测或高级可视化时读取
本文件。R/Python 是高级分析层，不替代 DuckDB 中的业务口径、数据质量检查和结果底座。

## 1. 分工原则

| 工作 | 首选 | 原因 |
| --- | --- | --- |
| 导入、类型化、连接、清洗、质量校验 | DuckDB SQL | 口径可见、可复跑、便于跨工具审计 |
| 明细下钻、窗口、同比环比、基线预测 | DuckDB SQL | 数据留在数据库内，可追到原始记录 |
| 回归、分类、聚类、因果、优化、时间序列模型 | R/Python | SQL 不适合复杂模型诊断和回测 |
| 复杂图形、模型比较、残差诊断 | R/Python | 统计图形生态成熟 |
| 不规则 Excel 工作表结构解析 | R/Python | 需要处理合并单元格、公式和相对锚点 |

纯 SQL 能可靠完成时不要引入脚本；引入 R/Python 时说明它解决了哪类 SQL 难以表达的问题。

## 2. 推荐工具栈

### R

- `tidyverse`：`dplyr`、`tidyr`、`readr`、`purrr` 等数据整理；
- `ggplot2`：统计图形和模型诊断；
- `lubridate`：日期、期间和时区；
- `DBI` + `duckdb`：直接查询和写入 DuckDB；`arrow` 用于 Parquet 交换；
- `tidymodels`、`forecast` / `fable` 等：按任务选择建模、重采样和时间序列回测；
- `readxl`、`tidyxl`：复杂 Excel 的单元格、合并和公式位置检查。

### Python

- `pandas`：标准表格分析、与统计/机器学习生态衔接；
- `polars`：较大数据量、多文件或高性能列式变换；
- `duckdb`：直接执行 SQL、注册 DataFrame 和写回表；
- `numpy`、`scipy`、`statsmodels`、`scikit-learn`：按任务选择统计和建模工具；
- `matplotlib` / `plotnine`：图形与诊断；
- `openpyxl`：不规则 Excel 的 sheet、合并区域、公式和单元格结构检查。

不要仅因熟悉某个库就切换栈。已有项目环境优先保持一致；缺少包时说明原因和安装范围，
不要静默改变算法或用不可验证的替代结果冒充原方法。

## 3. 分析输入契约

R/Python 开始前，SQL 应生成命名清晰的输入表：

```text
analysis_input_<topic>       # 分析粒度、特征、标签、期间和权重
analysis_input_<topic>_meta  # 范围、口径、过滤、缺失和生成时间
```

输入表必须：

- 明确主键/粒度、时间字段、标签和排除规则；
- 处理目标泄漏，尤其是时间序列不能使用未来信息构造特征；
- 保留必要的实体键用于回查，但不要把高基数 ID 直接当模型特征；
- 对大表只取任务所需列；不要复制整个工作库到脚本。

## 4. 执行位置与可复现性

- Studio 报告优先在 QMD 的 `{r}` / `{python}` 代码块中完成可复跑的建模和绘图，直接读取
  run 目录中的 `analysis.duckdb`。
- 独立脚本放在 `analysis/R/` 或 `analysis/Python/`，由明确入口执行；如果报告依赖独立
  脚本，要确保该脚本随报告交付或嵌入 QMD，不能留下不可迁移的本机绝对路径。
- 固定随机种子；记录运行时、包版本、输入范围和参数。
- 使用项目已有虚拟环境、`renv`、`uv`/`pip` 等依赖方式；缺库时先运行 `doctor` 和
  最小环境检查，再决定安装或替代方案。
- 严禁把凭据、数据库密钥或个人信息写入脚本和报告中间表。

## 5. 模型与验证

至少遵守：

1. 先给简单基线，再上复杂模型；没有超过基线或没有业务收益时保留更简单方案。
2. 时间预测按时间留出末尾区间，禁止随机切分；滚动/扩展窗口回测要反映实际训练周期。
3. 分类问题检查类别不平衡，报告混淆矩阵、精确率/召回率、AUC/PR-AUC 等适用指标，不能只
   报准确率。
4. 回归问题检查残差、异常点、共线性和外推边界，报告 MAE/RMSE 及相对基线改进。
5. 聚类报告稳定性、簇大小和业务轮廓，不把聚类标签直接命名为因果结论。
6. 因果问题先写清干预、结果、混杂和识别假设；没有设计依据时只作关联分析。
7. 任何数据泄漏、期间不完整、口径变化和样本偏差都要在结论中说明。

## 6. 结果回写

模型输出写回新的 DuckDB 表，不覆盖输入或源表：

```text
analysis_model_<topic>_metrics
analysis_model_<topic>_predictions
analysis_model_<topic>_summary
```

建议列：

```text
generated_at, method, model_version, target, population,
train_period, validation_method, metric, value,
feature_set_version, random_seed
```

预测表保留实体键、期间、预测值、适用区间（若有），以及是否超出训练范围的标记。
落库方式可用 R 的 `DBI::dbWriteTable` 或 Python 的 DuckDB 连接；数据量较大时先写
Parquet，再由 DuckDB 建表并执行质量检查。

## 7. 解释与交付

- 区分“SQL 证实的事实”“模型估计”“业务假设”；
- 报告基线、主要参数、验证方法、误差和适用边界；
- 高风险或不确定性高的结果给区间或敏感性分析，不只给单点预测；
- 报告保留输入表、脚本/QMD 代码和结果表路径，使结论可复跑。
