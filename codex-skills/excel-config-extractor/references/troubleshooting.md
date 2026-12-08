# Troubleshooting

## Anchor Not Found

Inspect the exact cell labels:

```bash
Rscript scripts/inspect_workbook.R workbook.xlsx --contains 分数总计
```

The configured match is case- and punctuation-sensitive. Prefer `text_contains` when visible punctuation varies.

## Wrong Header Column

Inspect repeated headers and confirm that the intended column has the most matches above the table boundary:

```bash
Rscript scripts/inspect_workbook.R workbook.xlsx --contains 得分
```

If multiple meaningfully different columns use the same label, extend the engine with a row-specific header locator instead of relying on count tie-breaking.

## Weight Column Picks a Group Total

Open `diagnostics` in the output row and check the resolved weight column. Tighten `coverage`, switch `choose`, or define a more specific relative locator. Verify against one known workbook total.

## Missing or Misaligned Rows

Diagnostics list the driver rows. Check the table `before` and `after` anchors. Do not fix the engine by hardcoding a row number unless the source template truly guarantees it.

## Formula Total Is Missing

Recalculate and save the workbook in Excel. The engine reads cached formula values and deliberately does not evaluate arbitrary Excel formulas in R.

## Generated Output Enters the Next Batch

Add the output filename prefix to `files.exclude`, or write the output outside the source folder.

## Some Files Fail While Others Pass

Run with `--limit` on the first failing file, inspect its anchor and header cells, and prefer a locator broad enough to accommodate legitimate template shifts. Keep genuinely malformed files visible as error rows rather than silently dropping them.

## Strict Regression

Use:

```bash
Rscript scripts/run_extract.R \
  --config config.yaml \
  --input source_folder \
  --output /tmp/regression.xlsx \
  --strict
```

Exit code `2` means at least one row did not reach the configured success status.
