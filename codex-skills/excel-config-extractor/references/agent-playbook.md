# Agent Playbook

Use this workflow when a colleague asks the Agent to inspect Excel files and produce checked results.

## Inputs To Resolve

Identify:

- One workbook file or one folder of workbooks.
- Whether an existing config matches the workbook template.
- The user-facing output language.
- The output path, or use a clearly named file in the working directory.

Do not require the user to know YAML or R terminology.

## Existing Quote Template

For a request such as “检查这些单位的报价 Excel”:

1. Run `scripts/inspect_workbook.R` on one workbook if its structure has not already been confirmed.
2. Use `assets/smart-design-quote-validation.yaml`.
3. Run with `--strict` on the file or folder.
4. Inspect the result workbook or runner output.
5. Report checked, passed, and failed counts; list failed units and reasons.

Command shape:

```bash
Rscript scripts/run_extract.R \
  --config assets/smart-design-quote-validation.yaml \
  --input "/path/to/file-or-folder" \
  --output "/path/to/智慧设计报价检查结果.xlsx" \
  --strict
```

If `Rscript` is not on `PATH`, locate the installed R executable. On Windows, common locations are under `C:\Program Files\R\R-*\bin\Rscript.exe`. On macOS, `/Library/Frameworks/R.framework/Resources/bin/Rscript` is common.

## New Or Changed Workbook Template

1. Inspect cells and formulas in one representative workbook.
2. Copy a relevant config asset; do not edit the installed skill asset in place unless the request is specifically to improve the reusable template.
3. Model metadata as `fields`, boundaries as `anchors`, repeated rows as `tables`, derived values as `metrics`, and row comparisons as `row_checks`.
4. Use `output.labels` for business-facing names.
5. Run `validate_config.R`.
6. Run one-file or `--limit 2` smoke tests.
7. Expand to the full folder only after expected results are observed.

## Missing Values

Do not infer business inputs:

- A blank tax rate is missing, not zero.
- A blank limit is missing, not permission to pass.
- A formula result without a cached value requires recalculation in Excel.
- A missing source total should fail validation, not be reconstructed silently.

Explain the missing source cell and why the dependent calculation cannot be completed.

## Colleague Delivery

Use a concise report:

```text
已检查 N 个单位：P 个通过，F 个未通过。

| 单位/文件 | 结论 | 原因 |
...

结果文件：...
```

When all checks pass, state the exact totals and tax rate only if they materially confirm the result. When checks fail, prioritize the failing rule and affected row/unit.
