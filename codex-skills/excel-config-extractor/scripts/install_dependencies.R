#!/usr/bin/env Rscript

packages <- c(
  "yaml",
  "tidyxl",
  "dplyr",
  "tidyr",
  "stringr",
  "tibble",
  "jsonlite",
  "writexl"
)

missing <- packages[
  !vapply(packages, requireNamespace, logical(1), quietly = TRUE)
]

if (length(missing) == 0) {
  cat("All extractor dependencies are installed.\n")
  quit(status = 0)
}

mirror <- Sys.getenv(
  "CRAN_MIRROR",
  unset = "https://mirrors.tuna.tsinghua.edu.cn/CRAN/"
)

cat("Installing missing packages:\n")
cat(paste0("- ", missing, collapse = "\n"), "\n")
cat("CRAN mirror:", mirror, "\n")

install.packages(missing, repos = mirror)

still_missing <- missing[
  !vapply(missing, requireNamespace, logical(1), quietly = TRUE)
]
if (length(still_missing) > 0) {
  stop(
    "Package installation failed: ",
    paste(still_missing, collapse = ", "),
    call. = FALSE
  )
}

cat("Dependency installation complete.\n")
