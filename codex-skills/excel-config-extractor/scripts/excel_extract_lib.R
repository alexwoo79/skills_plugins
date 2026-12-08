`%||%` <- function(value, fallback) {
  if (is.null(value) || length(value) == 0) fallback else value
}


as_character_vector <- function(value, default = character()) {
  if (is.null(value) || length(value) == 0) {
    return(default)
  }
  as.character(unlist(value, use.names = FALSE))
}


as_character_scalar <- function(value, default = NULL) {
  values <- as_character_vector(value, default = character())
  if (length(values) == 0) default else values[[1]]
}


as_logical_scalar <- function(value, default = FALSE) {
  if (is.null(value) || length(value) == 0) {
    return(default)
  }
  isTRUE(as.logical(value[[1]]))
}


as_numeric_scalar <- function(value, default = NA_real_) {
  if (is.null(value) || length(value) == 0) {
    return(default)
  }
  suppressWarnings(as.numeric(value[[1]]))
}


excel_col_letter <- function(col_number) {
  if (length(col_number) == 0 || is.na(col_number)) {
    return(NA_character_)
  }

  number <- as.integer(col_number)
  letters <- character()
  while (number > 0) {
    remainder <- (number - 1L) %% 26L
    letters <- c(LETTERS[remainder + 1L], letters)
    number <- (number - 1L) %/% 26L
  }
  paste0(letters, collapse = "")
}


normalize_text <- function(value) {
  stringr::str_trim(stringr::str_replace_all(value, "\\s+", " "))
}


config_supported_locators <- c(
  "label_value",
  "regex_match",
  "text_contains",
  "fixed_cell",
  "file_name_stem"
)

config_supported_anchor_locators <- c(
  "text_contains",
  "text_equals",
  "regex"
)

config_supported_column_locators <- c(
  "header",
  "numeric_left_of",
  "numeric_right_of",
  "fixed_column"
)

config_supported_metrics <- c(
  "weighted_sum",
  "sum",
  "mean",
  "count",
  "first",
  "last",
  "numeric_right_of_anchor",
  "arithmetic"
)

config_supported_validations <- c(
  "numeric_equal",
  "numeric_range",
  "required"
)

config_supported_row_operations <- c(
  "identity",
  "sum",
  "multiply",
  "subtract",
  "divide"
)

config_supported_comparators <- c(
  "equal",
  "not_equal",
  "less_than",
  "less_or_equal",
  "greater_than",
  "greater_or_equal"
)


validate_extractor_config <- function(config) {
  errors <- character()
  warnings <- character()

  add_error <- function(message) {
    errors <<- c(errors, message)
  }
  add_warning <- function(message) {
    warnings <<- c(warnings, message)
  }

  if (!is.list(config)) {
    return(list(
      valid = FALSE,
      errors = "配置文件必须解析为 YAML 对象",
      warnings = character()
    ))
  }

  schema_version <- as_character_scalar(config$schema_version)
  if (is.null(schema_version) || schema_version != "1") {
    add_error("schema_version 必须为 1")
  }

  if (is.null(as_character_scalar(config$name))) {
    add_error("缺少 name")
  }

  fields <- config$fields %||% list()
  if (!is.list(fields)) {
    add_error("fields 必须是对象")
    fields <- list()
  }

  for (field_name in names(fields)) {
    field <- fields[[field_name]]
    locator <- field$locator
    if (!is.list(locator)) {
      add_error(paste0("fields.", field_name, ".locator 缺失"))
      next
    }
    locator_kind <- as_character_scalar(locator$kind)
    if (
      is.null(locator_kind) ||
        !locator_kind %in% config_supported_locators
    ) {
      add_error(
        paste0(
          "fields.", field_name, ".locator.kind 不支持：",
          locator_kind %||% "<空>"
        )
      )
    }
  }

  anchors <- config$anchors %||% list()
  if (!is.list(anchors)) {
    add_error("anchors 必须是对象")
    anchors <- list()
  }
  for (anchor_name in names(anchors)) {
    anchor <- anchors[[anchor_name]]
    anchor_kind <- as_character_scalar(anchor$kind)
    if (
      is.null(anchor_kind) ||
        !anchor_kind %in% config_supported_anchor_locators
    ) {
      add_error(
        paste0(
          "anchors.", anchor_name, ".kind 不支持：",
          anchor_kind %||% "<空>"
        )
      )
    }
  }

  tables <- config$tables %||% list()
  if (!is.list(tables) || length(tables) == 0) {
    add_error("tables 至少需要一个表定义")
    tables <- list()
  }

  for (table_name in names(tables)) {
    table <- tables[[table_name]]
    columns <- table$columns %||% list()
    if (!is.list(columns) || length(columns) == 0) {
      add_error(paste0("tables.", table_name, ".columns 不能为空"))
      next
    }

    before_anchor <- as_character_scalar(table$before)
    if (!is.null(before_anchor) && !before_anchor %in% names(anchors)) {
      add_error(
        paste0(
          "tables.", table_name,
          ".before 引用了不存在的 anchor：", before_anchor
        )
      )
    }

    after_anchor <- as_character_scalar(table$after)
    if (!is.null(after_anchor) && !after_anchor %in% names(anchors)) {
      add_error(
        paste0(
          "tables.", table_name,
          ".after 引用了不存在的 anchor：", after_anchor
        )
      )
    }

    driver <- as_character_scalar(table$driver)
    if (is.null(driver) || !driver %in% names(columns)) {
      add_error(
        paste0(
          "tables.", table_name,
          ".driver 必须引用 columns 中的列"
        )
      )
    }

    for (column_name in names(columns)) {
      column <- columns[[column_name]]
      column_kind <- as_character_scalar(column$kind)
      if (
        is.null(column_kind) ||
          !column_kind %in% config_supported_column_locators
      ) {
        add_error(
          paste0(
            "tables.", table_name, ".columns.", column_name,
            ".kind 不支持：", column_kind %||% "<空>"
          )
        )
        next
      }
      if (
        column_kind %in% c("numeric_left_of", "numeric_right_of")
      ) {
        relative_to <- as_character_scalar(column$relative_to)
        if (
          is.null(relative_to) ||
            !relative_to %in% names(columns)
        ) {
          add_error(
            paste0(
              "tables.", table_name, ".columns.", column_name,
              ".relative_to 必须引用同一表的其他列"
            )
          )
        }
      }
    }
  }

  metrics <- config$metrics %||% list()
  if (!is.list(metrics) || length(metrics) == 0) {
    add_error("metrics 至少需要一个指标")
    metrics <- list()
  }
  for (metric_name in names(metrics)) {
    metric <- metrics[[metric_name]]
    metric_kind <- as_character_scalar(metric$kind)
    if (
      is.null(metric_kind) ||
        !metric_kind %in% config_supported_metrics
    ) {
      add_error(
        paste0(
          "metrics.", metric_name, ".kind 不支持：",
          metric_kind %||% "<空>"
        )
      )
    }

    if (metric_kind %in% c(
      "weighted_sum", "sum", "mean", "count", "first", "last"
    )) {
      table_name <- as_character_scalar(metric$table)
      if (is.null(table_name) || !table_name %in% names(tables)) {
        add_error(
          paste0(
            "metrics.", metric_name,
            ".table 引用了不存在的表：", table_name %||% "<空>"
          )
        )
      }
    }

    if (identical(metric_kind, "numeric_right_of_anchor")) {
      anchor_name <- as_character_scalar(metric$anchor)
      if (
        is.null(anchor_name) ||
          !anchor_name %in% names(anchors)
      ) {
        add_error(
          paste0(
            "metrics.", metric_name,
            ".anchor 引用了不存在的 anchor：",
            anchor_name %||% "<空>"
          )
        )
      }
    }

    if (identical(metric_kind, "arithmetic")) {
      operation <- as_character_scalar(metric$operation)
      if (
        is.null(operation) ||
          !operation %in% c("add", "subtract", "multiply", "divide")
      ) {
        add_error(
          paste0(
            "metrics.", metric_name,
            ".operation 必须是 add、subtract、multiply 或 divide"
          )
        )
      }
      left <- as_character_scalar(metric$left)
      right <- as_character_scalar(metric$right)
      metric_or_field_names <- c(names(fields), names(metrics))
      if (is.null(left) || !left %in% metric_or_field_names) {
        add_error(
          paste0(
            "metrics.", metric_name,
            ".left 引用了不存在的字段或指标：", left %||% "<空>"
          )
        )
      }
      if (is.null(right) || !right %in% metric_or_field_names) {
        add_error(
          paste0(
            "metrics.", metric_name,
            ".right 引用了不存在的字段或指标：", right %||% "<空>"
          )
        )
      }
    }
  }

  validations <- config$validations %||% list()
  if (!is.list(validations)) {
    add_error("validations 必须是对象")
    validations <- list()
  }
  available_values <- c(names(fields), names(metrics))
  for (validation_name in names(validations)) {
    validation <- validations[[validation_name]]
    validation_kind <- as_character_scalar(validation$kind)
    if (
      is.null(validation_kind) ||
        !validation_kind %in% config_supported_validations
    ) {
      add_error(
        paste0(
          "validations.", validation_name, ".kind 不支持：",
          validation_kind %||% "<空>"
        )
      )
      next
    }
    if (identical(validation_kind, "numeric_equal")) {
      left <- as_character_scalar(validation$left)
      right <- as_character_scalar(validation$right)
      if (is.null(left) || !left %in% available_values) {
        add_error(
          paste0(
            "validations.", validation_name,
            ".left 引用了不存在的字段或指标：", left %||% "<空>"
          )
        )
      }
      if (is.null(right) || !right %in% available_values) {
        add_error(
          paste0(
            "validations.", validation_name,
            ".right 引用了不存在的字段或指标：", right %||% "<空>"
          )
        )
      }
    }
    if (identical(validation_kind, "numeric_range")) {
      value_name <- as_character_scalar(validation$value)
      if (is.null(value_name) || !value_name %in% available_values) {
        add_error(
          paste0(
            "validations.", validation_name,
            ".value 引用了不存在的字段或指标：",
            value_name %||% "<空>"
          )
        )
      }
    }
  }

  row_checks <- config$row_checks %||% list()
  if (!is.list(row_checks)) {
    add_error("row_checks 必须是对象")
    row_checks <- list()
  }
  for (check_name in names(row_checks)) {
    check <- row_checks[[check_name]]
    table_name <- as_character_scalar(check$table)
    table <- tables[[table_name]]
    if (is.null(table)) {
      add_error(
        paste0(
          "row_checks.", check_name,
          ".table 引用了不存在的表：", table_name %||% "<空>"
        )
      )
      next
    }
    table_columns <- names(table$columns %||% list())
    validate_side <- function(side, side_name) {
      if (is.character(side) && length(side) == 1) {
        side_columns <- side
        side_operation <- "identity"
      } else if (is.list(side)) {
        side_columns <- as_character_vector(side$columns %||% side$column)
        side_operation <- as_character_scalar(side$operation, "identity")
      } else {
        add_error(
          paste0(
            "row_checks.", check_name, ".", side_name,
            " 必须是列名或 {columns, operation} 对象"
          )
        )
        return()
      }
      if (!side_operation %in% config_supported_row_operations) {
        add_error(
          paste0(
            "row_checks.", check_name, ".", side_name,
            ".operation 不支持：", side_operation
          )
        )
      }
      unknown <- setdiff(side_columns, table_columns)
      if (length(unknown) > 0) {
        add_error(
          paste0(
            "row_checks.", check_name, ".", side_name,
            " 引用了不存在的表列：",
            paste(unknown, collapse = ", ")
          )
        )
      }
    }
    validate_side(check$left, "left")
    validate_side(check$right, "right")
    comparator <- as_character_scalar(check$comparator)
    if (
      is.null(comparator) ||
        !comparator %in% config_supported_comparators
    ) {
      add_error(
        paste0(
          "row_checks.", check_name,
          ".comparator 不支持：", comparator %||% "<空>"
        )
      )
    }
  }

  output_names <- c(
    "file_name",
    names(fields),
    names(metrics),
    vapply(
      validations,
      function(validation) {
        as_character_scalar(validation$output) %||% "validation"
      },
      character(1)
    ),
    unlist(lapply(names(row_checks), function(name) {
      paste0(name, c("_passed", "_violation_count", "_violating_rows"))
    }), use.names = FALSE),
    "status",
    "note",
    "diagnostics"
  )
  duplicated_outputs <- unique(output_names[duplicated(output_names)])
  if (length(duplicated_outputs) > 0) {
    add_error(
      paste0(
        "输出字段名重复：",
        paste(duplicated_outputs, collapse = ", ")
      )
    )
  }

  if (length(fields) == 0) {
    add_warning("没有配置 fields；输出只包含指标、校验和诊断字段")
  }

  list(
    valid = length(errors) == 0,
    errors = errors,
    warnings = warnings
  )
}


load_extractor_config <- function(config_path) {
  if (!file.exists(config_path)) {
    stop("配置文件不存在：", config_path, call. = FALSE)
  }

  config <- yaml::read_yaml(config_path)
  validation <- validate_extractor_config(config)
  if (!isTRUE(validation$valid)) {
    stop(
      paste(
        "配置校验失败：",
        paste0("- ", validation$errors, collapse = "\n"),
        sep = "\n"
      ),
      call. = FALSE
    )
  }

  config
}


read_workbook_cells <- function(file_path, sheet = 1) {
  tidyxl::xlsx_cells(file_path, sheets = sheet)
}


text_cell_index <- function(cells) {
  cells %>%
    dplyr::filter(!is_blank, !is.na(character)) %>%
    dplyr::mutate(label = stringr::str_trim(character))
}


resolve_field_locator <- function(
  text_cells,
  all_cells,
  locator,
  file_path = NULL
) {
  kind <- as_character_scalar(locator$kind)

  if (identical(kind, "label_value")) {
    labels <- as_character_vector(locator$labels %||% locator$label)
    if (length(labels) == 0) {
      stop("label_value 需要 label 或 labels", call. = FALSE)
    }

    for (label in labels) {
      pattern <- paste0(label, "\\s*[：:]\\s*(.*)$")
      hit <- text_cells %>%
        dplyr::filter(stringr::str_detect(label, pattern)) %>%
        dplyr::arrange(row, col) %>%
        dplyr::slice(1)

      if (nrow(hit) > 0) {
        captured <- stringr::str_match(hit$label[[1]], pattern)[, 2]
        return(list(
          found = TRUE,
          value = normalize_text(captured),
          cell = hit
        ))
      }
    }

    return(list(found = FALSE, value = NA_character_, cell = NULL))
  }

  if (identical(kind, "regex_match")) {
    pattern <- as_character_scalar(locator$pattern)
    if (is.null(pattern)) {
      stop("regex_match 需要 pattern", call. = FALSE)
    }
    hit <- text_cells %>%
      dplyr::filter(stringr::str_detect(label, pattern)) %>%
      dplyr::arrange(row, col) %>%
      dplyr::slice(1)
    if (nrow(hit) == 0) {
      return(list(found = FALSE, value = NA_character_, cell = NULL))
    }

    group <- as.integer(locator$group %||% 0)
    matches <- stringr::str_match(hit$label[[1]], pattern)
    value <- if (group > 0 && ncol(matches) >= group + 1) {
      matches[, group + 1]
    } else {
      stringr::str_extract(hit$label[[1]], pattern)
    }
    return(list(found = TRUE, value = value, cell = hit))
  }

  if (identical(kind, "text_contains")) {
    values <- as_character_vector(locator$values %||% locator$value)
    hit <- text_cells %>%
      dplyr::filter(
        Reduce(
          `|`,
          lapply(values, function(value) {
            stringr::str_detect(label, stringr::fixed(value))
          })
        )
      ) %>%
      dplyr::arrange(row, col) %>%
      dplyr::slice(1)
    if (nrow(hit) == 0) {
      return(list(found = FALSE, value = NA_character_, cell = NULL))
    }
    return(list(
      found = TRUE,
      value = hit$label[[1]],
      cell = hit
    ))
  }

  if (identical(kind, "fixed_cell")) {
    address <- as_character_scalar(locator$address)
    if (is.null(address)) {
      stop("fixed_cell 需要 address", call. = FALSE)
    }
    hit <- all_cells %>%
      dplyr::filter(address == !!address) %>%
      dplyr::slice(1)
    if (nrow(hit) == 0) {
      return(list(found = FALSE, value = NA_character_, cell = NULL))
    }
    value <- if (!is.na(hit$character[[1]])) {
      hit$character[[1]]
    } else {
      hit$numeric[[1]]
    }
    return(list(found = TRUE, value = value, cell = hit))
  }

  if (identical(kind, "file_name_stem")) {
    if (is.null(file_path)) {
      stop("file_name_stem 缺少文件路径", call. = FALSE)
    }
    file_name <- basename(file_path)
    return(list(
      found = TRUE,
      value = sub("\\.[^.]+$", "", file_name),
      cell = NULL
    ))
  }

  stop("不支持的字段时间定位类型：", kind, call. = FALSE)
}


normalize_field_value <- function(value, field) {
  if (!isTRUE(field$normalize$remove_whitespace %||% FALSE)) {
    return(value)
  }
  if (is.character(value)) {
    stringr::str_replace_all(value, "\\s+", "")
  } else {
    value
  }
}


resolve_anchor <- function(text_cells, anchor) {
  kind <- as_character_scalar(anchor$kind)
  occurrence <- as_character_scalar(anchor$occurrence, "first")

  if (identical(kind, "text_contains")) {
    values <- as_character_vector(anchor$values %||% anchor$value)
    hits <- text_cells %>%
      dplyr::filter(
        Reduce(
          `|`,
          lapply(values, function(value) {
            stringr::str_detect(label, stringr::fixed(value))
          })
        )
      )
  } else if (identical(kind, "text_equals")) {
    values <- as_character_vector(anchor$values %||% anchor$value)
    hits <- text_cells %>% dplyr::filter(label %in% values)
  } else if (identical(kind, "regex")) {
    pattern <- as_character_scalar(anchor$pattern)
    hits <- text_cells %>%
      dplyr::filter(stringr::str_detect(label, pattern))
  } else {
    stop("不支持的 anchor 类型：", kind, call. = FALSE)
  }

  hits <- hits %>% dplyr::arrange(row, col)
  if (nrow(hits) == 0) {
    return(NULL)
  }
  if (identical(occurrence, "last")) {
    hits %>% dplyr::slice(dplyr::n())
  } else {
    hits %>% dplyr::slice(1)
  }
}


resolve_header_column <- function(text_cells, column, max_row = Inf) {
  value <- as_character_scalar(column$text %||% column$values)
  if (is.null(value)) {
    stop("header 列定位需要 text", call. = FALSE)
  }

  match_type <- as_character_scalar(column$match, "exact")
  hits <- text_cells %>% dplyr::filter(row < max_row)

  if (identical(match_type, "exact")) {
    hits <- hits %>% dplyr::filter(label == value)
  } else if (identical(match_type, "contains")) {
    hits <- hits %>%
      dplyr::filter(stringr::str_detect(label, stringr::fixed(value)))
  } else if (identical(match_type, "regex")) {
    hits <- hits %>% dplyr::filter(stringr::str_detect(label, value))
  } else {
    stop("header.match 必须是 exact、contains 或 regex", call. = FALSE)
  }

  if (nrow(hits) == 0) {
    stop("未找到表头列：", value, call. = FALSE)
  }

  column_counts <- hits %>%
    dplyr::count(col) %>%
    dplyr::arrange(dplyr::desc(n), col)

  as.integer(column_counts$col[[1]])
}


resolve_numeric_relative_column <- function(
  cells,
  driver_rows,
  relative_col,
  direction,
  coverage,
  choose
) {
  candidates <- cells %>%
    dplyr::filter(
      row %in% driver_rows,
      if (identical(direction, "left")) col < relative_col else col > relative_col,
      data_type == "numeric",
      !is.na(numeric)
    ) %>%
    dplyr::group_by(col) %>%
    dplyr::summarise(
      n_rows = dplyr::n_distinct(row),
      .groups = "drop"
    )

  if (identical(coverage, "all")) {
    candidates <- candidates %>% dplyr::filter(n_rows == length(driver_rows))
  } else {
    candidates <- candidates %>% dplyr::filter(n_rows > 0)
  }

  if (nrow(candidates) == 0) {
    stop(
      paste0(
        "未找到得分行 ", direction, "侧的数字列；",
        "coverage=", coverage
      ),
      call. = FALSE
    )
  }

  if (identical(choose, "leftmost")) {
    candidates <- candidates %>% dplyr::arrange(col)
  } else {
    candidates <- candidates %>% dplyr::arrange(dplyr::desc(col))
  }

  as.integer(candidates$col[[1]])
}


resolve_table_columns <- function(
  cells,
  text_cells,
  table,
  before_row
) {
  columns <- table$columns
  resolved <- list()
  details <- list()

  for (column_name in names(columns)) {
    column <- columns[[column_name]]
    kind <- as_character_scalar(column$kind)
    if (identical(kind, "header")) {
      resolved[[column_name]] <- resolve_header_column(
        text_cells,
        column,
        max_row = before_row
      )
      details[[column_name]] <- excel_col_letter(resolved[[column_name]])
    } else if (identical(kind, "fixed_column")) {
      resolved[[column_name]] <- as.integer(column$column)
      details[[column_name]] <- excel_col_letter(resolved[[column_name]])
    }
  }

  driver <- as_character_scalar(table$driver)
  if (is.null(resolved[[driver]])) {
    stop(
      "driver 列必须先通过 header 或 fixed_column 定位：" ,
      driver,
      call. = FALSE
    )
  }

  rows <- cells %>%
    dplyr::filter(
      col == resolved[[driver]],
      row < before_row,
      data_type == "numeric",
      !is.na(numeric)
    ) %>%
    dplyr::arrange(row) %>%
    dplyr::pull(row)

  if (length(rows) == 0) {
    stop("driver 列中没有找到有效数字行", call. = FALSE)
  }

  remaining <- setdiff(names(columns), names(resolved))
  while (length(remaining) > 0) {
    progressed <- FALSE

    for (column_name in remaining) {
      column <- columns[[column_name]]
      kind <- as_character_scalar(column$kind)
      if (!kind %in% c("numeric_left_of", "numeric_right_of")) {
        next
      }

      relative_to <- as_character_scalar(column$relative_to)
      if (is.null(resolved[[relative_to]])) {
        next
      }

      resolved[[column_name]] <- resolve_numeric_relative_column(
        cells = cells,
        driver_rows = rows,
        relative_col = resolved[[relative_to]],
        direction = if (identical(kind, "numeric_left_of")) "left" else "right",
        coverage = as_character_scalar(column$coverage, "any"),
        choose = as_character_scalar(column$choose, "rightmost")
      )
      details[[column_name]] <- excel_col_letter(resolved[[column_name]])
      progressed <- TRUE
    }

    if (!progressed) {
      stop(
        paste0(
          "无法解析表列依赖：",
          paste(remaining, collapse = ", ")
        ),
        call. = FALSE
      )
    }

    remaining <- setdiff(names(columns), names(resolved))
  }

  list(
    columns = resolved,
    column_letters = details,
    rows = rows,
    driver = driver
  )
}


build_table_data <- function(cells, table, resolved) {
  table_data <- tibble::tibble(row = resolved$rows)

  for (column_name in names(resolved$columns)) {
    column_number <- resolved$columns[[column_name]]
    column_spec <- table$columns[[column_name]]
    value_type <- as_character_scalar(column_spec$value_type, "numeric")

    if (identical(value_type, "text")) {
      values <- cells %>%
        dplyr::filter(
          col == column_number,
          row %in% resolved$rows,
          !is.na(character)
        ) %>%
        dplyr::arrange(row) %>%
        dplyr::select(row, value = character)
    } else {
      values <- cells %>%
        dplyr::filter(
          col == column_number,
          row %in% resolved$rows,
          data_type == "numeric",
          !is.na(numeric)
        ) %>%
        dplyr::arrange(row) %>%
        dplyr::select(row, value = numeric)
    }

    values <- values %>% dplyr::distinct(row, .keep_all = TRUE)
    names(values)[names(values) == "value"] <- column_name
    table_data <- dplyr::left_join(table_data, values, by = "row")

    if (isTRUE(column_spec$fill_down)) {
      table_data <- table_data %>%
        dplyr::arrange(row) %>%
        tidyr::fill(dplyr::all_of(column_name), .direction = "down")
    }
  }

  table_data
}


normalize_metric_percent <- function(value, percent_mode = NULL) {
  mode <- as_character_scalar(percent_mode, "none")
  if (identical(mode, "divide_100")) {
    return(value / 100)
  }
  if (identical(mode, "auto")) {
    if (abs(value) > 1) value / 100 else value
  } else {
    value
  }
}


compute_metric <- function(metric_name, metric, context) {
  kind <- as_character_scalar(metric$kind)

  if (kind %in% c(
    "weighted_sum", "sum", "mean", "count", "first", "last"
  )) {
    table_name <- as_character_scalar(metric$table)
    table_data <- context$tables[[table_name]]
    if (is.null(table_data)) {
      stop("指标引用的表尚未提取：", table_name, call. = FALSE)
    }

    if (identical(kind, "weighted_sum")) {
      value_col <- as_character_scalar(metric$value_column)
      weight_col <- as_character_scalar(metric$weight_column)
      if (
        is.null(value_col) ||
          is.null(weight_col) ||
          !all(c(value_col, weight_col) %in% names(table_data))
      ) {
        stop("weighted_sum 的 value_column 或 weight_column 无效", call. = FALSE)
      }
      valid <- !is.na(table_data[[value_col]]) &
        !is.na(table_data[[weight_col]])
      if (!any(valid)) {
        stop("weighted_sum 没有可计算的明细行", call. = FALSE)
      }
      return(sum(
        table_data[[value_col]][valid] * table_data[[weight_col]][valid]
      ))
    }

    value_col <- as_character_scalar(metric$column)
    if (is.null(value_col) || !value_col %in% names(table_data)) {
      stop("指标引用的 table 列不存在：", value_col %||% "<空>", call. = FALSE)
    }
    values <- table_data[[value_col]]

    if (identical(kind, "count")) {
      return(sum(!is.na(values)))
    }
    if (identical(kind, "sum")) {
      return(sum(values, na.rm = TRUE))
    }
    if (identical(kind, "mean")) {
      return(mean(values, na.rm = TRUE))
    }
    if (identical(kind, "first")) {
      values <- values[!is.na(values)]
      return(if (length(values)) values[[1]] else NA_real_)
    }
    if (identical(kind, "last")) {
      values <- values[!is.na(values)]
      return(if (length(values)) values[[length(values)]] else NA_real_)
    }
  }

  if (identical(kind, "numeric_right_of_anchor")) {
    anchor_name <- as_character_scalar(metric$anchor)
    anchor <- context$anchors[[anchor_name]]
    if (is.null(anchor)) {
      stop("指标引用的 anchor 未找到：", anchor_name, call. = FALSE)
    }

    candidates <- context$cells %>%
      dplyr::filter(
        row == anchor$row[[1]],
        col > anchor$col[[1]],
        data_type == "numeric",
        !is.na(numeric)
      ) %>%
      dplyr::arrange(col)

    if (nrow(candidates) > 0) {
      choose <- as_character_scalar(metric$choose, "first_right")
      value <- if (identical(choose, "last_right")) {
        candidates$numeric[[nrow(candidates)]]
      } else {
        candidates$numeric[[1]]
      }
      return(normalize_metric_percent(value, metric$percent))
    }

    row_text <- context$text_cells %>%
      dplyr::filter(row == anchor$row[[1]], col > anchor$col[[1]]) %>%
      dplyr::arrange(col) %>%
      dplyr::pull(label)
    numbers <- suppressWarnings(as.numeric(
      stringr::str_extract(row_text, "-?\\d+(?:\\.\\d+)?")
    ))
    numbers <- numbers[!is.na(numbers)]
    if (
      length(numbers) == 0 &&
        isTRUE(metric$allow_missing %||% FALSE)
    ) {
      return(NA_real_)
    }
    if (length(numbers) == 0) {
      stop("anchor 右侧未找到数字", call. = FALSE)
    }
    return(normalize_metric_percent(numbers[[1]], metric$percent))
  }

  if (identical(kind, "arithmetic")) {
    left_name <- as_character_scalar(metric$left)
    right_name <- as_character_scalar(metric$right)
    left <- suppressWarnings(as.numeric(context$values[[left_name]]))
    right <- suppressWarnings(as.numeric(context$values[[right_name]]))
    left <- left + as_numeric_scalar(metric$left_add, 0)
    right <- right + as_numeric_scalar(metric$right_add, 0)

    if (
      length(left) == 0 ||
        length(right) == 0 ||
        is.na(left) ||
        is.na(right)
    ) {
      if (isTRUE(metric$allow_missing %||% FALSE)) {
        return(NA_real_)
      }
      stop(
        "arithmetic 指标输入缺失：",
        left_name,
        " / ",
        right_name,
        call. = FALSE
      )
    }

    operation <- as_character_scalar(metric$operation)
    if (identical(operation, "add")) return(left + right)
    if (identical(operation, "subtract")) return(left - right)
    if (identical(operation, "multiply")) return(left * right)
    if (identical(operation, "divide")) {
      if (right == 0) {
        if (isTRUE(metric$allow_missing %||% FALSE)) {
          return(NA_real_)
        }
        stop("arithmetic 指标除数为 0", call. = FALSE)
      }
      return(left / right)
    }
    stop("不支持的 arithmetic.operation：", operation, call. = FALSE)
  }

  stop("不支持的指标类型：", kind, call. = FALSE)
}


apply_validation <- function(validation, values) {
  kind <- as_character_scalar(validation$kind)

  if (identical(kind, "numeric_equal")) {
    left_name <- as_character_scalar(validation$left)
    right_name <- as_character_scalar(validation$right)
    left_label <- as_character_scalar(validation$left_label, left_name)
    right_label <- as_character_scalar(validation$right_label, right_name)
    left <- suppressWarnings(as.numeric(values[[left_name]]))
    right <- suppressWarnings(as.numeric(values[[right_name]]))
    tolerance <- as_numeric_scalar(validation$tolerance, 0)

    if (
      length(left) == 0 ||
        length(right) == 0 ||
        is.na(left) ||
        is.na(right)
    ) {
      missing_message <- as_character_scalar(
        validation$missing_message,
        paste0(left_label, " 或 ", right_label, " 缺失，无法比较")
      )
      return(list(
        value = FALSE,
        note = missing_message
      ))
    }

    passed <- abs(left - right) <= tolerance
    list(
      value = passed,
      note = if (passed) {
        NA_character_
      } else {
        paste0(
          left_label, "=", format(left, trim = TRUE),
          "，", right_label, "=", format(right, trim = TRUE),
          "，差值=", format(left - right, trim = TRUE)
        )
      }
    )
  } else if (identical(kind, "numeric_range")) {
    value_name <- as_character_scalar(validation$value)
    value_label <- as_character_scalar(validation$label, value_name)
    value <- suppressWarnings(as.numeric(values[[value_name]]))
    minimum <- as_numeric_scalar(validation$min, -Inf)
    maximum <- as_numeric_scalar(validation$max, Inf)

    if (length(value) == 0 || is.na(value)) {
      if (isTRUE(validation$skip_if_missing %||% FALSE)) {
        return(list(value = FALSE, note = NA_character_))
      }
      return(list(
        value = FALSE,
        note = as_character_scalar(
          validation$missing_message,
          paste0(value_label, " 缺失，无法检查数值范围")
        )
      ))
    }

    passed <- value >= minimum && value <= maximum
    list(
      value = passed,
      note = if (passed) {
        NA_character_
      } else {
        paste0(
          value_label, "=", format(value, trim = TRUE),
          "，不在 [", format(minimum, trim = TRUE),
          ", ", format(maximum, trim = TRUE), "] 范围内"
        )
      }
    )
  } else if (identical(kind, "required")) {
    required_names <- as_character_vector(validation$fields)
    field_labels <- validation$field_labels %||% list()
    display_names <- vapply(
      required_names,
      function(name) {
        as_character_scalar(field_labels[[name]], name)
      },
      character(1)
    )
    missing <- required_names[vapply(
      required_names,
      function(name) {
        value <- values[[name]]
        length(value) == 0 || is.null(value) || is.na(value) ||
          (is.character(value) && !nzchar(value))
      },
      logical(1)
    )]
    missing_display <- display_names[required_names %in% missing]
    list(
      value = length(missing) == 0,
      note = if (length(missing) == 0) {
        NA_character_
      } else {
        as_character_scalar(
          validation$missing_message,
          paste0("必填字段未填写：", paste(missing_display, collapse = "、"))
        )
      }
    )
  } else {
    stop("不支持的校验类型：", kind, call. = FALSE)
  }
}


evaluate_row_side <- function(table_data, side) {
  if (is.character(side) && length(side) == 1) {
    columns <- side
    operation <- "identity"
  } else {
    columns <- as_character_vector(side$columns %||% side$column)
    operation <- as_character_scalar(side$operation, "identity")
  }

  values <- table_data[columns]
  if (any(!columns %in% names(table_data))) {
    stop("row check 引用了不存在的列", call. = FALSE)
  }

  if (identical(operation, "identity")) {
    if (length(columns) != 1) {
      stop("identity 只能指定一个列", call. = FALSE)
    }
    return(suppressWarnings(as.numeric(values[[1]])))
  }

  numeric_values <- lapply(values, function(value) {
    suppressWarnings(as.numeric(value))
  })
  matrix_values <- as.data.frame(numeric_values)

  if (identical(operation, "sum")) {
    return(rowSums(matrix_values, na.rm = FALSE))
  }
  if (identical(operation, "multiply")) {
    return(apply(matrix_values, 1, prod, na.rm = FALSE))
  }
  if (identical(operation, "subtract")) {
    if (ncol(matrix_values) < 2) {
      stop("subtract 至少需要两列", call. = FALSE)
    }
    return(matrix_values[[1]] - rowSums(matrix_values[-1], na.rm = FALSE))
  }
  if (identical(operation, "divide")) {
    if (ncol(matrix_values) != 2) {
      stop("divide 必须恰好指定两列", call. = FALSE)
    }
    return(matrix_values[[1]] / matrix_values[[2]])
  }

  stop("不支持的 row check 操作：", operation, call. = FALSE)
}


run_row_check <- function(check_name, check, table_data) {
  left <- evaluate_row_side(table_data, check$left)
  right <- evaluate_row_side(table_data, check$right)
  tolerance <- as_numeric_scalar(check$tolerance, 0)
  comparator <- as_character_scalar(check$comparator)

  missing <- is.na(left) | is.na(right)
  passed <- rep(FALSE, nrow(table_data))
  passed[!missing] <- switch(
    comparator,
    equal = abs(left[!missing] - right[!missing]) <= tolerance,
    not_equal = abs(left[!missing] - right[!missing]) > tolerance,
    less_than = left[!missing] < right[!missing] - tolerance,
    less_or_equal = left[!missing] <= right[!missing] + tolerance,
    greater_than = left[!missing] > right[!missing] + tolerance,
    greater_or_equal = left[!missing] >= right[!missing] - tolerance,
    stop("不支持的 comparator：", comparator, call. = FALSE)
  )

  violating_rows <- table_data$row[!passed]
  details <- Map(
    function(row, left_value, right_value, row_passed) {
      list(
        row = row,
        left = left_value,
        right = right_value,
        passed = row_passed
      )
    },
    table_data$row,
    left,
    right,
    passed
  )

  list(
    passed = all(passed),
    violation_count = sum(!passed),
    violating_rows = violating_rows,
    details = details,
    enforce = as_logical_scalar(check$enforce, TRUE)
  )
}


empty_value_for <- function(name) {
  if (grepl("(^is_|_match$|_valid$)", name)) {
    FALSE
  } else {
    NA
  }
}


finalize_output_record <- function(result, config) {
  output <- config$output %||% list()

  omit_columns <- as_character_vector(output$omit_columns)
  if (length(omit_columns) > 0) {
    result <- result[setdiff(names(result), omit_columns)]
  }

  labels <- output$labels %||% list()
  if (is.list(labels)) {
    for (technical_name in names(labels)) {
      if (technical_name %in% names(result)) {
        names(result)[names(result) == technical_name] <-
          as_character_scalar(labels[[technical_name]], technical_name)
      }
    }
  }

  boolean_labels <- output$boolean_labels %||% list()
  if (is.list(boolean_labels) && length(boolean_labels) > 0) {
    true_value <- boolean_labels[["true"]] %||%
      boolean_labels[["TRUE"]]
    false_value <- boolean_labels[["false"]] %||%
      boolean_labels[["FALSE"]]
    true_label <- as_character_scalar(true_value, "TRUE")
    false_label <- as_character_scalar(false_value, "FALSE")
    for (name in names(result)) {
      if (is.logical(result[[name]]) && length(result[[name]]) == 1) {
        result[[name]] <- if (isTRUE(result[[name]])) true_label else false_label
      }
    }
  }

  empty_text <- as_character_scalar(output$empty_text)
  if (!is.null(empty_text)) {
    for (name in names(result)) {
      if (
        is.character(result[[name]]) &&
          length(result[[name]]) == 1 &&
          !is.na(result[[name]]) &&
          !nzchar(result[[name]])
      ) {
        result[[name]] <- empty_text
      }
    }
  }

  result
}


make_failure_result <- function(file_path, config, error_message) {
  fields <- config$fields %||% list()
  metrics <- config$metrics %||% list()
  validations <- config$validations %||% list()
  row_checks <- config$row_checks %||% list()
  labels <- config$output$status_labels %||% list()

  result <- list(file_name = basename(file_path))
  for (name in names(fields)) {
    result[[name]] <- NA
  }
  for (name in names(metrics)) {
    result[[name]] <- NA_real_
  }
  for (validation in validations) {
    output <- as_character_scalar(validation$output) %||% "validation"
    result[[output]] <- FALSE
  }
  for (check_name in names(row_checks)) {
    result[[paste0(check_name, "_passed")]] <- FALSE
    result[[paste0(check_name, "_violation_count")]] <- NA_integer_
    result[[paste0(check_name, "_violating_rows")]] <- NA_character_
  }
  result$status <- as_character_scalar(labels$error, "读取异常")
  result$note <- error_message
  result$diagnostics <- NA_character_
  tibble::as_tibble(finalize_output_record(result, config))
}


extract_workbook_with_config <- function(file_path, config) {
  sheet <- config$sheet %||% 1
  cells <- read_workbook_cells(file_path, sheet)
  text_cells <- text_cell_index(cells)

  context <- list(
    cells = cells,
    text_cells = text_cells,
    anchors = list(),
    tables = list()
  )
  diagnostics <- list(anchors = list(), tables = list())
  notes <- character()
  hard_errors <- character()
  result <- list(file_name = basename(file_path))

  for (anchor_name in names(config$anchors %||% list())) {
    anchor <- resolve_anchor(text_cells, config$anchors[[anchor_name]])
    context$anchors[[anchor_name]] <- anchor
    if (is.null(anchor)) {
      notes <- c(notes, paste0("未找到 anchor：", anchor_name))
      diagnostics$anchors[[anchor_name]] <- NULL
    } else {
      diagnostics$anchors[[anchor_name]] <- list(
        address = anchor$address[[1]],
        label = anchor$label[[1]],
        row = anchor$row[[1]],
        column = excel_col_letter(anchor$col[[1]])
      )
    }
  }

  for (field_name in names(config$fields %||% list())) {
    field <- config$fields[[field_name]]
    resolved <- resolve_field_locator(
      text_cells,
      cells,
      field$locator,
      file_path = file_path
    )
    value <- if (isTRUE(resolved$found)) {
      normalize_field_value(resolved$value, field)
    } else {
      NA
    }
    result[[field_name]] <- value

    if (
      !isTRUE(resolved$found) &&
        isTRUE(field$required %||% FALSE)
    ) {
      hard_errors <- c(hard_errors, paste0("必填字段未识别：", field_name))
    }
  }

  for (table_name in names(config$tables %||% list())) {
    table <- config$tables[[table_name]]
    before_name <- as_character_scalar(table$before)
    before <- if (is.null(before_name)) NULL else context$anchors[[before_name]]
    if (!is.null(before_name) && is.null(before)) {
      stop("表 ", table_name, " 的 before anchor 未找到：", before_name, call. = FALSE)
    }

    after_name <- as_character_scalar(table$after)
    after <- if (is.null(after_name)) NULL else context$anchors[[after_name]]
    if (!is.null(after_name) && is.null(after)) {
      stop("表 ", table_name, " 的 after anchor 未找到：", after_name, call. = FALSE)
    }

    before_row <- if (is.null(before)) Inf else before$row[[1]]
    resolved <- resolve_table_columns(
      cells,
      text_cells,
      table,
      before_row = before_row
    )

    if (!is.null(after)) {
      resolved$rows <- resolved$rows[resolved$rows > after$row[[1]]]
    }

    table_data <- build_table_data(cells, table, resolved)
    context$tables[[table_name]] <- table_data
    diagnostics$tables[[table_name]] <- list(
      driver = resolved$driver,
      columns = resolved$column_letters,
      rows = resolved$rows
    )
  }

  metric_values <- list()
  context$values <- result
  for (metric_name in names(config$metrics %||% list())) {
    metric_values[[metric_name]] <- compute_metric(
      metric_name,
      config$metrics[[metric_name]],
      context
    )
    result[[metric_name]] <- metric_values[[metric_name]]
    context$values[[metric_name]] <- metric_values[[metric_name]]
  }

  all_values <- c(
    result[names(config$fields %||% list())],
    metric_values
  )

  row_check_failed <- FALSE
  diagnostics$row_checks <- list()
  for (check_name in names(config$row_checks %||% list())) {
    check <- config$row_checks[[check_name]]
    table_name <- as_character_scalar(check$table)
    table_data <- context$tables[[table_name]]
    if (is.null(table_data)) {
      stop("row check 引用的表尚未提取：", table_name, call. = FALSE)
    }
    checked <- run_row_check(check_name, check, table_data)
    result[[paste0(check_name, "_passed")]] <- checked$passed
    result[[paste0(check_name, "_violation_count")]] <-
      checked$violation_count
    result[[paste0(check_name, "_violating_rows")]] <- if (
      length(checked$violating_rows) == 0
    ) {
      ""
    } else {
      paste(checked$violating_rows, collapse = ", ")
    }
    diagnostics$row_checks[[check_name]] <- list(
      passed = checked$passed,
      violation_count = checked$violation_count,
      violating_rows = checked$violating_rows
    )
    if (isTRUE(checked$enforce) && !isTRUE(checked$passed)) {
      row_check_failed <- TRUE
      check_label <- as_character_scalar(check$label, check_name)
      notes <- c(
        notes,
        paste0(
          check_label, "未通过，涉及行：",
          paste(checked$violating_rows, collapse = ", ")
        )
      )
    }
  }

  validation_failed <- row_check_failed
  for (validation_name in names(config$validations %||% list())) {
    validation <- config$validations[[validation_name]]
    validated <- apply_validation(validation, all_values)
    output <- as_character_scalar(validation$output) %||% validation_name
    result[[output]] <- validated$value
    if (!isTRUE(validated$value)) {
      validation_failed <- TRUE
      if (!is.na(validated$note)) {
        notes <- c(notes, validated$note)
      }
    }
  }

  labels <- config$output$status_labels %||% list()
  result$status <- if (length(hard_errors) > 0) {
    as_character_scalar(labels$error, "提取异常")
  } else if (validation_failed) {
    as_character_scalar(labels$failed, "校验失败")
  } else {
    as_character_scalar(labels$ok, "通过")
  }

  notes <- c(hard_errors, notes)
  result$note <- paste(notes[!is.na(notes) & nzchar(notes)], collapse = "；")

  if (!isFALSE(config$output$include_diagnostics %||% TRUE)) {
    result$diagnostics <- as.character(
      jsonlite::toJSON(
        diagnostics,
        auto_unbox = TRUE,
        null = "null",
        na = "null"
      )
    )
  }

  tibble::as_tibble(finalize_output_record(result, config))
}


process_workbook_with_config <- function(file_path, config) {
  tryCatch(
    extract_workbook_with_config(file_path, config),
    error = function(error) {
      make_failure_result(
        file_path,
        config,
        paste0("文件读取失败：", conditionMessage(error))
      )
    }
  )
}


find_input_files <- function(input_path, config, pattern = NULL, recursive = NULL) {
  file_pattern <- pattern %||%
    as_character_scalar(config$files$pattern, "\\.xlsx$")
  is_recursive <- recursive %||%
    as_logical_scalar(config$files$recursive, FALSE)
  exclusions <- as_character_vector(
    config$files$exclude,
    default = c("^~\\$", "^\\.~")
  )

  if (file.exists(input_path) && !dir.exists(input_path)) {
    if (!grepl(file_pattern, basename(input_path), ignore.case = TRUE)) {
      return(character())
    }
    return(normalizePath(input_path, winslash = "/", mustWork = TRUE))
  }

  files <- list.files(
    input_path,
    pattern = file_pattern,
    full.names = TRUE,
    recursive = is_recursive,
    ignore.case = TRUE
  )

  excluded <- rep(FALSE, length(files))
  for (exclusion in exclusions) {
    excluded <- excluded |
      stringr::str_detect(basename(files), exclusion)
  }
  files[!excluded]
}


parse_cli_arguments <- function(args) {
  result <- list(positional = character())
  index <- 1L

  while (index <= length(args)) {
    argument <- args[[index]]
    if (argument %in% c("-h", "--help")) {
      result$help <- TRUE
      index <- index + 1L
      next
    }

    if (argument %in% c("--recursive", "--strict", "--quiet")) {
      key <- sub("^--", "", argument)
      result[[key]] <- TRUE
      index <- index + 1L
      next
    }

    if (stringr::str_starts(argument, "--")) {
      if (stringr::str_detect(argument, "=")) {
        pieces <- stringr::str_split_fixed(argument, "=", 2)
        key <- sub("^--", "", pieces[[1]])
        value <- pieces[[2]]
      } else {
        key <- sub("^--", "", argument)
        if (index == length(args)) {
          stop("参数缺少值：", argument, call. = FALSE)
        }
        index <- index + 1L
        value <- args[[index]]
      }
      result[[key]] <- value
      index <- index + 1L
      next
    }

    result$positional <- c(result$positional, argument)
    index <- index + 1L
  }

  result
}


format_config_validation <- function(validation) {
  lines <- character()
  if (length(validation$errors) > 0) {
    lines <- c(lines, "Errors:", paste0("- ", validation$errors))
  }
  if (length(validation$warnings) > 0) {
    lines <- c(lines, "Warnings:", paste0("- ", validation$warnings))
  }
  paste(lines, collapse = "\n")
}
