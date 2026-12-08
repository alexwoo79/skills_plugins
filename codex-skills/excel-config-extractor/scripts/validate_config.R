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

args <- commandArgs(trailingOnly = TRUE)
if (length(args) == 0 || args[[1]] %in% c("-h", "--help")) {
  cat(
    "用法：validate_config.R <config.yaml>\n",
    "校验通过时退出码为 0，失败时为 1。\n",
    sep = ""
  )
  quit(status = if (length(args) == 0) 1 else 0)
}

if (!requireNamespace("yaml", quietly = TRUE)) {
  stop("缺少 R 包：yaml", call. = FALSE)
}

config_path <- path.expand(args[[1]])
if (!file.exists(config_path)) {
  stop("配置文件不存在：", config_path, call. = FALSE)
}

config <- yaml::read_yaml(config_path)
validation <- validate_extractor_config(config)

if (length(validation$warnings) > 0) {
  message("配置警告：")
  for (warning in validation$warnings) {
    message("- ", warning)
  }
}

if (!isTRUE(validation$valid)) {
  cat("配置校验失败：\n")
  for (error in validation$errors) {
    cat("- ", error, "\n", sep = "")
  }
  quit(status = 1)
}

cat("配置校验通过：", config$name, "\n", sep = "")
cat("字段数：", length(config$fields %||% list()), "\n", sep = "")
cat("表数：", length(config$tables %||% list()), "\n", sep = "")
cat("指标数：", length(config$metrics %||% list()), "\n", sep = "")
cat("校验数：", length(config$validations %||% list()), "\n", sep = "")
