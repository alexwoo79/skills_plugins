---
name: excel-config-extractor-go
description: Inspect, validate, and run Go/excelize extractors for complex or irregular Excel workbooks using declarative YAML configs. Use for explicitly requested quote checks, form extraction, multi-file comparisons, totals validation, or reproducible batch checks; do not use for ordinary tabular Excel ingestion, OCR, or unstructured analysis.
---

# Excel Config Extractor Go

Use the bundled Go CLI to inspect representative workbooks, validate a YAML
config, and run deterministic extractions with either one workbook or a folder
of versioned workbooks.

This skill targets complex layouts where fields, anchors, repeated rows,
relative numeric columns, fill-down, formulas, and row-level checks matter. For
ordinary tabular `.xlsx` analysis, use DuckDB, pandas, or Polars instead.

## Choose The Task Mode

- For the existing smart-design quote template, start with
  [assets/smart-design-quote-validation.yaml](assets/smart-design-quote-validation.yaml).
- For the performance-responsibility template, start with
  [assets/performance-responsibility.yaml](assets/performance-responsibility.yaml).
- For a new workbook or field set, inspect one representative workbook and
  create a new config using [references/config-schema.md](references/config-schema.md).
- For non-exact anchors, headers, or derived columns, read
  [references/locator-rules.md](references/locator-rules.md).
- If a check fails, read [references/troubleshooting.md](references/troubleshooting.md)
  before changing the engine.
- To compare this Go/excelize engine with the R/tidyxl implementation, read
  [references/go-vs-r-comparison.md](references/go-vs-r-comparison.md).

## CLI Entry Point

The portable wrapper builds the bundled Go module into `bin/` (or a temporary
directory when the skill is read-only) and executes the binary directly. This
preserves `--strict` exit code `2`; `go run` would collapse it to exit code `1`.

```bash
scripts/excel-extractor inspect workbook.xlsx --max-row 40 --output /tmp/cells.csv
scripts/excel-extractor validate assets/smart-design-quote-validation.yaml
scripts/excel-extractor extract \
  --config assets/smart-design-quote-validation.yaml \
  --input /path/to/file-or-folder \
  --output /tmp/result.xlsx \
  --strict
```

To create a faster standalone binary:

```bash
cd skill/excel-config-extractor-go
go build -o bin/excel-config-extractor ./cmd/excel-config-extractor
```

On Windows, use `scripts\excel-extractor.cmd` or run the following from the
skill directory:

```powershell
go run ./cmd/excel-config-extractor inspect workbook.xlsx
```

## Workflow

1. Inspect one representative workbook:

   ```bash
   scripts/excel-extractor inspect workbook.xlsx --max-row 40 --output /tmp/cells.csv
   ```

2. Reuse an applicable asset config or author a config with
   [references/config-schema.md](references/config-schema.md).

3. Validate the config:

   ```bash
   scripts/excel-extractor validate config.yaml
   ```

4. Run a smoke test on at most two files:

   ```bash
   scripts/excel-extractor extract \
     --config config.yaml \
     --input /path/to/folder \
     --output /tmp/smoke.xlsx \
     --limit 2 \
     --strict
   ```

5. Run the full batch only after the smoke test matches expected anchors,
   columns, rows, totals, and failure status.

## Configuration Rules

- Keep the engine declarative. Supported operations include field and header
  lookup, anchors, numeric columns relative to a driver column, Excel-row
  joins, fill-down, metrics, safe arithmetic, validations, and row checks.
- Do not add arbitrary Go or Excel formula expressions to YAML. When a new
  operation is required, add a reviewed operation to the Go engine.
- Keep each workbook template in its own versioned config. Do not make
  performance-responsibility labels universal defaults.
- Prefer stable anchors and relative row/column relationships over hardcoded
  cells. Use `fixed_cell` only for deliberately fixed positions.
- Mark identity fields `required: true`; use validations for numeric
  relationships such as source total versus recomputed total.
- Keep source workbooks read-only; write results only to the requested output.
- Use `output.labels`, `output.boolean_labels`, `output.omit_columns`, and
  `output.empty_text` for Chinese business-facing reports instead of exposing
  internal field names.
- Never invent a missing tax rate, unit price, limit, or total. Return a failed
  check with a concise reason.

## Output Contract

`extract` writes one row per workbook with fields, metrics, row-check outputs,
validation outputs, `status`, `note`, and optional JSON `diagnostics`.

- Exit code `0`: extraction completed; in non-strict mode this includes failed
  records.
- Exit code `1`: config, input, or runtime error.
- Exit code `2`: invalid CLI usage, or `--strict` found at least one failed
  record.
- `--strict` still writes the output workbook before returning `2`.
- `inspect` writes CSV to stdout unless `--output` is supplied.
- Progress, summary, and failure reasons are written to stderr.

## Required Agent Closeout

After a check, report:

1. Number of workbooks checked.
2. Number passed and failed.
3. Each failing unit or filename and its concise reason.
4. The generated result-file link or path.

Keep the user-facing result compact; do not dump the whole result table unless
asked.
