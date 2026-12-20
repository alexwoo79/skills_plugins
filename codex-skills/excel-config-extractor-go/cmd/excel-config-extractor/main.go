// Command excel-config-extractor inspects and validates irregular Excel
// workbooks using declarative YAML configurations.
package main

import (
	"os"

	"github.com/alexwoo79/duckdb-report/skill/excel-config-extractor-go/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
