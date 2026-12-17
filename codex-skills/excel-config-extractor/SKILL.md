---
name: excel-config-extractor
description: Inspect and validate Excel workbooks, create YAML extraction templates, and run reusable R batch checks for single files or folders. Use only for explicitly requested quote checks, irregular forms, specific field extraction, row-level comparisons, totals, and reproducible batch extraction; do not use for ordinary tabular Excel ingestion or routine DuckDB/pandas/Polars analysis, scanned documents, OCR, or transformations that lack explicit locator rules.
---

# Excel Config Extractor

Build and run deterministic R extractors from a YAML configuration. Keep workbook labels, locator logic, calculations, validation, and business-facing column labels in the config; keep the extraction procedure in the scripts.

Use this skill only when the user explicitly requests specific extraction or checking from complex Excel workbooks, irregular forms, or a folder/versioned family of the same template. For ordinary tabular `.xlsx` ingestion, merging, or analysis, use DuckDB, pandas, or Polars instead; do not invoke this skill merely because a file is an Excel workbook.

## Choose The Task Mode

- If the user asks to check the existing smart-design quote template, start with [smart-design-quote-validation.yaml](assets/smart-design-quote-validation.yaml).
- If the user asks for a new workbook or new fields, inspect a representative workbook and author a new config using [config-schema.md](references/config-schema.md).
- If the user is a colleague asking the Agent to complete the whole task, follow [agent-playbook.md](references/agent-playbook.md).
- If a test fails, read [troubleshooting.md](references/troubleshooting.md) before changing the R engine.

## Workflow

1. Inspect one representative workbook before writing or changing a config:

   ```bash
   Rscript scripts/inspect_workbook.R workbook.xlsx --max-row 40 --output /tmp/cells.csv
   ```

2. Start from a relevant example in `assets/`, or create a config with the schema in [config-schema.md](references/config-schema.md).

3. Read [locator-rules.md](references/locator-rules.md) whenever a field, anchor, header, row driver, or derived column is not an exact text match.

4. Validate the configuration:

   ```bash
   Rscript scripts/validate_config.R config.yaml
   ```

5. Smoke-test a small subset before the full batch:

   ```bash
   Rscript scripts/run_extract.R \
     --config config.yaml \
     --input /path/to/folder \
     --output /tmp/smoke.xlsx \
     --limit 2 \
     --strict
   ```

`--input` accepts either one `.xlsx` file or a folder. A folder produces one output row per workbook.

6. Run the batch only after the smoke test passes:

   ```bash
   Rscript scripts/run_extract.R \
     --config config.yaml \
     --input /path/to/folder \
     --output /path/to/result.xlsx \
     --strict
   ```

If `Rscript` is not on `PATH` on macOS, invoke the installed R framework executable explicitly, for example `/Library/Frameworks/R.framework/Resources/bin/Rscript`.

## Configuration Rules

- Keep the engine declarative. Supported operations include text and header lookup, numeric columns relative to a driver column, Excel-row joins, fill-down, row-level comparisons, aggregation, safe arithmetic, and numeric validation.
- Do not add arbitrary R expressions to YAML. When a required operation is absent, extend the R engine with a reviewed metric or locator kind.
- Treat each workbook template as its own versioned config. Copy and edit the sample; do not make the performance-responsibility labels universal defaults.
- Prefer stable anchors and relative row/column relationships over hardcoded cells. Use `fixed_cell` only when the template is deliberately fixed.
- Set `required: true` for identity fields that must exist. Use validations for numeric relationships such as source-total versus recomputed-total.
- Keep source workbooks read-only. Write extracted records only to the requested output file.
- When the user expects a Chinese business report, configure `output.labels`, `output.boolean_labels`, `output.omit_columns`, and `output.empty_text`; do not expose raw internal field names.
- Never invent a missing tax rate, unit price, limit, or total. Return a failed check with a concise reason.

## Output Contract

The runner writes one row per workbook, followed by configured field and metric columns. Each row check contributes `{name}_passed`, `{name}_violation_count`, and `{name}_violating_rows`. Validation outputs, `status`, `note`, and optionally a JSON `diagnostics` column follow. Diagnostics record resolved anchors, columns, rows, and row-check outcomes so a failed mapping can be traced back to Excel.

The process exits with code `2` under `--strict` when any record does not reach the configured success status. The output file is still produced.

## Required Agent Closeout

After a check, report:

1. Number of workbooks checked.
2. Number passed and failed.
3. Each failing unit or filename and its concise reason.
4. The generated result-file link or path.

Keep the user-facing result compact; do not dump the entire result table unless asked.

## Troubleshooting

Use [troubleshooting.md](references/troubleshooting.md) when an anchor or column is not found, merged weights need fill-down, formula results are missing, or a file unexpectedly enters the batch.

Examples:

- [performance-responsibility.yaml](assets/performance-responsibility.yaml): file-level weighted totals and validation.
- [smart-design-quote-validation.yaml](assets/smart-design-quote-validation.yaml): unit-agnostic, multi-file row checks plus tax calculations.
