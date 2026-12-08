#!/usr/bin/env Rscript

script_argument <- grep(
  "^--file=",
  commandArgs(trailingOnly = FALSE),
  value = TRUE
)
script_dir <- if (length(script_argument) == 0) {
  getwd()
} else {
  dirname(normalizePath(sub("^--file=", "", script_argument[[1]])))
}

source(file.path(script_dir, "excel_extract_lib.R"))

usage <- paste(
  "用法：",
  "  run_extract.R --config <config.yaml> --input <file-or-folder> [options]",
  "",
  "可省略 --config、--input、--output，改用三个位置参数：",
  "  run_extract.R <config.yaml> <file-or-folder> [output.xlsx]",
  "",
  "选项：",
  "  --output <file.xlsx>  指定输出文件",
  "  --pattern <regex>     覆盖配置中的文件匹配规则",
  "  --recursive           递归扫描子文件夹",
  "  --limit <N>           只处理前 N 个文件，适合试运行",
  "  --strict              存在未通过文件时以状态码 2 退出",
  "  --quiet               不显示逐文件进度",
  "  -h, --help            显示帮助",
  sep = "\n"
)

args <- parse_cli_arguments(commandArgs(trailingOnly = TRUE))

if (isTRUE(args$help)) {
  cat(usage, "\n")
  quit(status = 0)
}

config_path <- args$config %||% args$positional[[1]]
input_path <- args$input %||% args$positional[[2]]
output_path <- args$output %||% args$positional[[3]]

if (is.null(config_path) || is.null(input_path)) {
  cat(usage, "\n")
  quit(status = 1)
}

required_packages <- c(
  "yaml",
  "tidyxl",
  "dplyr",
  "tidyr",
  "stringr",
  "tibble",
  "jsonlite",
  "writexl"
)
missing_packages <- required_packages[
  !vapply(required_packages, requireNamespace, logical(1), quietly = TRUE)
]
if (length(missing_packages) > 0) {
  stop(
    paste0(
      "缺少 R 包：",
      paste(missing_packages, collapse = ", "),
      "。请先安装后再运行。"
    ),
    call. = FALSE
  )
}

suppressPackageStartupMessages({
  library(yaml)
  library(tidyxl)
  library(dplyr)
  library(tidyr)
  library(stringr)
  library(tibble)
  library(jsonlite)
  library(writexl)
})

config_path <- path.expand(config_path)
input_path <- path.expand(input_path)

if (!file.exists(input_path)) {
  stop("输入文件或文件夹不存在：", input_path, call. = FALSE)
}

config <- load_extractor_config(config_path)
files <- find_input_files(
  input_path,
  config,
  pattern = args$pattern,
  recursive = if (isTRUE(args$recursive)) TRUE else NULL
)

if (length(files) == 0) {
  stop("没有找到可处理的文件", call. = FALSE)
}

limit <- if (is.null(args$limit)) {
  length(files)
} else {
  max(1L, min(length(files), as.integer(args$limit)))
}
files <- files[seq_len(limit)]

output_path <- output_path %||% file.path(
  if (dir.exists(input_path)) input_path else dirname(input_path),
  paste0(
    as_character_scalar(config$name, "extract"),
    "_",
    format(Sys.time(), "%Y%m%d_%H%M%S"),
    ".xlsx"
  )
)
output_path <- path.expand(output_path)
if (!grepl("\\.xlsx$", output_path, ignore.case = TRUE)) {
  output_path <- paste0(output_path, ".xlsx")
}
output_dir <- dirname(output_path)
if (!dir.exists(output_dir)) {
  dir.create(output_dir, recursive = TRUE, showWarnings = FALSE)
}
if (!dir.exists(output_dir)) {
  stop("无法创建输出目录：", output_dir, call. = FALSE)
}

message("配置文件：", normalizePath(config_path, winslash = "/", mustWork = TRUE))
message("输入路径：", normalizePath(input_path, winslash = "/", mustWork = TRUE))
message("待处理文件：", length(files))

progress <- NULL
if (!isTRUE(args$quiet)) {
  progress <- utils::txtProgressBar(min = 0, max = length(files), style = 3)
}

results <- vector("list", length(files))
for (index in seq_along(files)) {
  results[[index]] <- process_workbook_with_config(files[[index]], config)
  if (!is.null(progress)) {
    utils::setTxtProgressBar(progress, index)
  }
}
if (!is.null(progress)) {
  close(progress)
  cat("\n")
}

summary_table <- dplyr::bind_rows(results)
writexl::write_xlsx(summary_table, output_path)

if (!file.exists(output_path) || file.info(output_path)$size == 0) {
  stop("Excel 写入失败：", output_path, call. = FALSE)
}

ok_label <- as_character_scalar(
  config$output$status_labels$ok,
  "ok"
)
status_column <- if ("status" %in% names(summary_table)) {
  "status"
} else {
  as_character_scalar(config$output$labels$status, "status")
}
if (!status_column %in% names(summary_table)) {
  stop("输出结果缺少状态列", call. = FALSE)
}
failed_count <- sum(summary_table[[status_column]] != ok_label, na.rm = TRUE)

message("处理完成：", nrow(summary_table), " 行")
message("通过：", nrow(summary_table) - failed_count)
message("未通过：", failed_count)
message("输出文件：", normalizePath(output_path, winslash = "/", mustWork = TRUE))

if (failed_count > 0) {
  issue_rows <- summary_table[
    summary_table[[status_column]] != ok_label,
    intersect(
      c(
        "file_name",
        "status",
        "note",
        as_character_scalar(config$output$labels$file_name, "file_name"),
        status_column,
        as_character_scalar(config$output$labels$note, "note")
      ),
      names(summary_table)
    ),
    drop = FALSE
  ]
  cat("\n需要复核的文件：\n")
  print(issue_rows, row.names = FALSE)
}

if (isTRUE(args$strict) && failed_count > 0) {
  quit(status = 2)
}
