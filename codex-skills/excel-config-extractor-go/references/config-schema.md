# Extraction Config Schema

Configuration is YAML with `schema_version: 1`. Use the fields below as the supported contract.

## Top-Level Structure

```yaml
schema_version: 1
name: descriptive_name
files: {}
sheet: 1
fields: {}
anchors: {}
tables: {}
metrics: {}
validations: {}
output: {}
row_checks: {}
```

## Files

```yaml
files:
  pattern: '\.xlsx$'
  recursive: false
  exclude:
    - '^~\$'
    - '^\.~'
    - '^extracted_'
```

`pattern` and each `exclude` value are Go-compatible regular expressions
(RE2 syntax). Existing template patterns such as `\.xlsx$`, `^~\$`, and
`^\d{4}` are compatible. Exclusions apply to the basename. Exclude generated
outputs when they are written into the same source folder.

## Sheet

`sheet` may be a one-based sheet index or a worksheet name.

## Fields

Each field becomes an output column with the same name.

```yaml
fields:
  department:
    locator:
      kind: label_value
      label: 部门
    normalize:
      remove_whitespace: false
    required: false
```

Supported field locator kinds are documented in [locator-rules.md](locator-rules.md). A missing required field adds an extraction error to the record.

## Anchors

Anchors identify boundary labels and same-row numeric values.

```yaml
anchors:
  total:
    kind: text_contains
    values:
      - 分数总计
      - 总分
    occurrence: first
```

Anchor locators must be `text_contains`, `text_equals`, or `regex`.

## Tables

Each table is driven by a numeric column. Rows are joined by their Excel row number.

```yaml
tables:
  tasks:
    before: total
    after: optional_start_anchor
    driver: score
    columns:
      score:
        kind: header
        text: 得分
        match: exact
        value_type: numeric
      weight:
        kind: numeric_left_of
        relative_to: score
        coverage: any
        choose: rightmost
        fill_down: true
        value_type: numeric
```

- `before`: optional anchor name. Driver values must be above this anchor row.
- `after`: optional anchor name. Driver values must be below this anchor row.
- `driver`: column name in `columns`; only rows with numeric driver values are retained.
- `fill_down`: carries a numeric or text value forward after joining by Excel row.
- `coverage: all` requires a candidate column on every driver row; `any` allows merged or sparse values.
- `choose: rightmost` or `leftmost` resolves the candidate closest to the relative column in the requested direction.

## Metrics

Metrics become output columns.

```yaml
metrics:
  calculated_score:
    kind: weighted_sum
    table: tasks
    value_column: score
    weight_column: weight
  source_total:
    kind: numeric_right_of_anchor
    anchor: total
    choose: first_right
```

Supported kinds:

- `weighted_sum`: sum `value_column * weight_column` for the named table.
- `sum`, `mean`, `count`, `first`, `last`: aggregate `column` from the named table.
- `numeric_right_of_anchor`: read numeric cells to the right of an anchor on the same row.
- `arithmetic`: apply `add`, `subtract`, `multiply`, or `divide` to named fields or metrics; `left_add` and `right_add` shift operands before the operation.

For `numeric_right_of_anchor`, `allow_missing: true` returns `NA` when no number exists. `percent: auto` converts values above 1 from percentage points to decimal form; `percent: divide_100` always divides by 100.

## Validations

```yaml
validations:
  score_match:
    kind: numeric_equal
    left: calculated_score
    right: source_total
    tolerance: 0.05
    output: is_match
```

`numeric_equal` compares configured fields or metrics. `required` validates a list of configured field or metric names:

```yaml
validations:
  identity_complete:
    kind: required
    fields:
      - name
      - department
    output: identity_complete
```

`numeric_range` validates `value` against `min` and `max`, inclusive.

## Row Checks

Row checks evaluate the same comparison on every row of one table:

```yaml
row_checks:
  price_within_limit:
    table: tasks
    left:
      columns:
        - unit_price
    right:
      columns:
        - price_limit
    comparator: less_or_equal
    tolerance: 0
  subtotal_correct:
    table: tasks
    left:
      columns:
        - area
        - unit_price
      operation: multiply
    right:
      columns:
        - reported_subtotal
    comparator: equal
    tolerance: 0.01
```

Side operations are `identity`, `sum`, `multiply`, `subtract`, and `divide`. Comparators are `equal`, `not_equal`, `less_than`, `less_or_equal`, `greater_than`, and `greater_or_equal`. Set `enforce: false` to report a row check without affecting overall status.

Each check produces:

- `{name}_passed`
- `{name}_violation_count`
- `{name}_violating_rows`, a JSON array containing row number and compared values

## Output

```yaml
output:
  include_diagnostics: true
  empty_text: "—"
  omit_columns:
    - row_check_violation_count
  boolean_labels:
    "true": "Yes"
    "false": "No"
  labels:
    calculated_total: "Calculated total"
    source_total: "Source total"
  status_labels:
    ok: matched
    failed: validation_failed
    error: extraction_error
```

Use `labels` to expose business-facing column names while keeping technical names in the rest of the config. `omit_columns` removes technical diagnostic columns, `boolean_labels` converts logical outputs to readable values, and `empty_text` replaces empty strings in character columns.

Output columns are ordered as: `file_name`, fields, metrics, row-check outputs, validation outputs, `status`, `note`, `diagnostics` before applying `omit_columns` and `labels`. Field, metric, validation, and row-check output names must be unique.
