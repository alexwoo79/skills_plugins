#!/usr/bin/env Rscript

usage <- paste(
  "用法：",
  "  inspect_workbook.R <workbook.xlsx> [options]",
  "",
  "选项：",
  "  --sheet <name-or-index>  工作表名称或序号，默认 1",
  "  --contains <text>        只显示包含指定文字的非空单元格",
  "  --max-row <N>            限制最大行号",
  "  --output <cells.csv>     将完整单元格清单写为 CSV",
  "  -h, --help               显示帮助",
  sep = "\n"
)

args <- commandArgs(trailingOnly = TRUE)
if (length(args) == 0 || args[[1]] %in% c("-h", "--help")) {
  cat(usage, "\n")
  quit(status = if (length(args) == 0) 1 else 0)
}

input_path <- path.expand(args[[1]])
sheet <- 1
contains <- NULL
max_row <- Inf
output_path <- NULL

index <- 2L
while (index <= length(args)) {
  option <- args[[index]]
  if (index == length(args)) {
    stop("参数缺少值：", option, call. = FALSE)
  }
  value <- args[[index + 1L]]
  if (identical(option, "--sheet")) {
    sheet <- suppressWarnings(as.integer(value))
    if (is.na(sheet)) sheet <- value
  } else if (identical(option, "--contains")) {
    contains <- value
  } else if (identical(option, "--max-row")) {
    max_row <- as.integer(value)
  } else if (identical(option, "--output")) {
    output_path <- path.expand(value)
  } else {
    stop("未知参数：", option, call. = FALSE)
  }
  index <- index + 2L
}

if (!file.exists(input_path)) {
  stop("工作簿不存在：", input_path, call. = FALSE)
}
required_packages <- c("tidyxl", "dplyr", "stringr")
missing_packages <- required_packages[
  !vapply(required_packages, requireNamespace, logical(1), quietly = TRUE)
]
if (length(missing_packages) > 0) {
  stop("缺少 R 包：", paste(missing_packages, collapse = ", "), call. = FALSE)
}

suppressPackageStartupMessages({
  library(tidyxl)
  library(dplyr)
  library(stringr)
})

cells <- tidyxl::xlsx_cells(input_path, sheets = sheet) %>%
  dplyr::filter(!is_blank, row <= max_row)

if (!is.null(contains)) {
  cells <- cells %>%
    dplyr::filter(
      !is.na(character) &
        stringr::str_detect(character, stringr::fixed(contains))
    )
}

cells <- cells %>%
  dplyr::arrange(row, col) %>%
  dplyr::select(dplyr::any_of(c(
    "sheet",
    "address",
    "row",
    "col",
    "character",
    "numeric",
    "logical",
    "date",
    "data_type",
    "formula",
    "content"
  )))

if (is.null(output_path)) {
  print(cells, n = Inf, width = Inf)
} else {
  output_dir <- dirname(output_path)
  if (!dir.exists(output_dir)) {
    dir.create(output_dir, recursive = TRUE, showWarnings = FALSE)
  }
  utils::write.csv(cells, output_path, row.names = FALSE, na = "")
  message("单元格清单已写入：", normalizePath(output_path, mustWork = TRUE))
}
