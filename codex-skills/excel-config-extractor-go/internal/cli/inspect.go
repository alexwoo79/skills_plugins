package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/alexwoo79/duckdb-report/skill/excel-config-extractor-go/internal/excelconfig"
)

func newInspectCommand() *cobra.Command {
	var (
		sheet    string
		contains string
		maxRow   int
		output   string
	)
	command := &cobra.Command{
		Use:   "inspect <workbook.xlsx>",
		Short: "List non-empty cells from one worksheet",
		Args:  exactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			if maxRow < 0 {
				return &ExitError{Code: 2, Err: fmt.Errorf("--max-row must be non-negative")}
			}
			cells, err := excelconfig.InspectWorkbook(
				args[0],
				parseSheetSelector(sheet),
				contains,
				maxRow,
			)
			if err != nil {
				return err
			}
			if output == "" {
				return excelconfig.WriteInspectCSV(command.OutOrStdout(), cells)
			}
			directory := filepath.Dir(output)
			if err := os.MkdirAll(directory, 0o755); err != nil {
				return fmt.Errorf("create inspect output directory: %w", err)
			}
			file, err := os.Create(output)
			if err != nil {
				return fmt.Errorf("create inspect output: %w", err)
			}
			writeErr := excelconfig.WriteInspectCSV(file, cells)
			closeErr := file.Close()
			if writeErr != nil {
				return writeErr
			}
			if closeErr != nil {
				return fmt.Errorf("close inspect output: %w", closeErr)
			}
			absolute, _ := filepath.Abs(output)
			fmt.Fprintf(command.ErrOrStderr(), "单元格清单已写入：%s\n", absolute)
			return nil
		},
	}
	command.Flags().StringVar(&sheet, "sheet", "1", "worksheet name or one-based index")
	command.Flags().StringVar(&contains, "contains", "", "only show text cells containing this value")
	command.Flags().IntVar(&maxRow, "max-row", 0, "maximum Excel row number (0 means no limit)")
	command.Flags().StringVar(&output, "output", "", "write the complete cell list to CSV")
	return command
}

func parseSheetSelector(value string) excelconfig.SheetSelector {
	if index, err := strconv.Atoi(value); err == nil && index >= 1 {
		return excelconfig.SheetSelector{Index: index, Set: true}
	}
	return excelconfig.SheetSelector{Name: value, Set: true}
}
