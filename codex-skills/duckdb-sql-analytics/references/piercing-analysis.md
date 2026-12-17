# DuckDB 穿透式分析

用于从总指标、异常或业务问题出发，沿维度、期间和明细逐层下钻，形成可复跑的证据链。
它描述分析顺序和交付物，不预设具体行业口径。

## 1. 先固定问题与证据边界

开始查询前明确：

- 要解释的指标、目标期间和比较期间；
- 业务事实表、维度表、状态字段和主键/粒度；
- 指标是金额、数量、比率还是去重实体，分母是什么；
- 数据更新时间和最新完整期间，避免把未完成期间当下降；
- 哪些结论需要 SQL 事实，哪些需要 R/Python 推断。

已经存在 `sql/`、`query-pages.json` 或 QMD 时，先读取它们，复用已验证口径，不另起一套
同名指标。

## 2. 建立质量闸门

先物化或输出：

- `analysis_quality_summary`：行数、粒度重复、空值、越界、勾稽和期间覆盖；
- `analysis_quality_issues`：问题键、字段、原始值、严重度和来源位置；
- `analysis_scope`：分析期间、过滤条件、主键、源表和生成时间。

质量 error 未解决时，不能把后续差异直接解释为业务变化。

## 3. 建立指标树

把总指标拆成可相加或可解释的部分，例如：

```text
收入
  ├─ 区域 / 渠道 / 产品
  ├─ 新客 / 老客
  ├─ 订单量 × 客单价
  └─ 单价 × 数量 × 折扣
```

不能直接相加的比率要保留分子和分母，例如利润率必须输出收入和利润，不能只比较百分比。
每个分解层先按期间和维度汇总，再定位贡献最大的变化，不在未聚合明细上直接做占比或排名。

## 4. 穿透查询顺序

1. **基线与总览**：目标期、比较期、变化额、变化率和期间完整度。
2. **维度分解**：按地区、渠道、产品、客户类型等定位主要贡献和拖累项。
3. **交叉定位**：在贡献最大的维度上继续下钻到第二维度或分群。
4. **明细验证**：回到订单、记录或实体明细，抽查正负异常及关键边界样本。
5. **归因拆分**：区分规模变化、结构变化、单价/费率变化和新增/流失实体。
6. **结论回查**：把结论用独立查询重算，确认不是重复键、错误连接或缺失期间导致。

建议的工作结果表：

```text
analysis_kpi_overview
analysis_drill_<dimension>
analysis_compare_<period>
analysis_evidence_<topic>
```

表中保留关键粒度字段和 `period_start` / `period_end`，证据表保留可回溯的记录键和来源表。

## 5. 更新与前后比对

没有现成版本列时，用稳定业务键和期间快照比对：

```sql
WITH current_rows AS (
    SELECT * FROM current_snapshot
), previous_rows AS (
    SELECT * FROM previous_snapshot
)
SELECT
    coalesce(c.business_key, p.business_key) AS business_key,
    CASE
        WHEN p.business_key IS NULL THEN 'added'
        WHEN c.business_key IS NULL THEN 'removed'
        WHEN c.row_fingerprint <> p.row_fingerprint THEN 'changed'
        ELSE 'unchanged'
    END AS change_type
FROM current_rows c
FULL OUTER JOIN previous_rows p USING (business_key);
```

比对时注意：

- 指纹要排除生成时间、加载批次等非业务字段；
- 浮点值先按业务精度取整，时区和日期先统一，NULL 语义要显式定义；
- `updated_at` 新但业务字段未变，不能算业务修改；
- 删除需结合保留策略和快照覆盖范围，避免把尚未回补的历史期间误判为删除；
- 迟到数据、版本重述和新增数据源要单独标记。

## 6. 复杂差异何时交给 R/Python

以下情形在 SQL 完成质量检查和分析输入表后，可转
[advanced-analysis.md](advanced-analysis.md)：

- 需要统计显著性、置信区间或假设检验；
- 需要回归、聚类、分类、因果推断或机器学习；
- 需要时间序列模型而不是可解释基线；
- 需要变量筛选、交互效应、残差诊断或模型比较；
- 需要复杂图形探索或大量模型组合比较。

Python/R 的输入应是已物化的 `analysis_input_*` 或明确快照，结果写回 `analysis_*`，不直接
改写原始事实表。

## 7. 交付与追问

最终回答至少包含：

- 结论及其证据表/SQL；
- 主要贡献项、拖累项和异常样本；
- 数据范围、期间完整性和质量限制；
- 事实、统计推断、业务假设分开表述；
- 下一层可继续下钻的维度或明细查询。

需要复跑时，把核心查询整理为有序 `.sql` 文件和 `run_all.sql`；报告中的每张表应能追溯到
一个物化结果表。
