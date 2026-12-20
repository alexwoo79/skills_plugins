# Locator Rules

Use locators to describe structure observed in a representative workbook.
Resolution is deterministic and based on normalized `excelize` cells.

## Field Locators

| Kind | Configuration | Result |
|---|---|---|
| `label_value` | `label: 姓名` or `labels: [姓名, Name]` | Text after the first matching label and Chinese or English colon |
| `regex_match` | `pattern`, optional `group` | First regex match in row/column reading order |
| `text_contains` | `value` or `values` | Entire matched cell text |
| `fixed_cell` | `address: H3` | Cell text when present, otherwise its numeric value |
| `file_name_stem` | none | Workbook filename without its extension |

`label_value` example:

```yaml
locator:
  kind: label_value
  labels:
    - 姓名
    - Name
```

## Anchor Locators

| Kind | Configuration | Use |
|---|---|---|
| `text_contains` | `values` | Labels with punctuation or prefixes, such as `分数总计：` |
| `text_equals` | `values` | Exact-header boundaries |
| `regex` | `pattern` | Dynamic labels such as quarter names |

`occurrence: first` is the default; use `occurrence: last` only when later occurrences are demonstrably the intended boundary.

## Header Column Locators

```yaml
kind: header
text: 得分
match: exact
```

`match` may be `exact`, `contains`, or `regex`. If a repeated header occurs in several rows but the same column, the engine selects the column with the most matches. Search is limited to rows above the table's `before` anchor.

## Numeric Relative Column Locators

```yaml
kind: numeric_left_of
relative_to: score
coverage: any
choose: rightmost
```

The engine first finds driver rows using the table driver column. It then counts numeric candidate columns on those rows.

- `numeric_left_of` searches columns with a number smaller than the relative column number.
- `numeric_right_of` searches columns with a number larger than the relative column number.
- `coverage: any` accepts a column with at least one numeric driver-row value.
- `coverage: all` requires a numeric value on every driver row.
- `choose: rightmost` selects the largest column number among candidates.
- `choose: leftmost` selects the smallest column number among candidates.

Frequently the nearest numeric column is the per-item weight, while a farther-left column is a section total. Verify the resolved column in the workbook before relying on the config.

## Excel-Row Join

Table columns are first represented as `(row, value)` and then joined by Excel row number. Do not pair columns by vector position: title rows and repeated headers make positions non-contiguous.

## Fill-Down

`fill_down: true` carries the last non-missing value down the ordered driver rows. Use it when:

- a merged cell is stored only at the top-left origin;
- a section weight applies to several detail rows;
- a label repeats implicitly rather than on every row.

Do not use fill-down when every row has an independent value but an earlier metadata block may have a number in the same column. In that case tighten the table bounds or use a cleaner locator.

## Formula Cells

The Go engine reads cached formula results exposed by `excelize`. If the
cached result is missing, ask the source owner to recalculate and save the
workbook in Excel. The extractor deliberately does not evaluate arbitrary
Excel formulas.
