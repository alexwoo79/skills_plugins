package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alexwoo79/duckdb-report/skill/excel-config-extractor-go/internal/excelconfig"
)

func newValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <config.yaml>",
		Short: "Validate an extraction YAML configuration",
		Args:  exactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			config, err := excelconfig.ReadConfig(args[0])
			if err != nil {
				return err
			}
			validation := excelconfig.ValidateConfig(config)
			for _, warning := range validation.Warnings {
				fmt.Fprintf(command.ErrOrStderr(), "配置警告：- %s\n", warning)
			}
			if !validation.Valid {
				fmt.Fprintln(command.ErrOrStderr(), "配置校验失败：")
				for _, issue := range validation.Errors {
					fmt.Fprintf(command.ErrOrStderr(), "- %s\n", issue)
				}
				return &ExitError{
					Code:   1,
					Err:    fmt.Errorf("config validation failed"),
					Silent: true,
				}
			}
			fmt.Fprintf(command.OutOrStdout(), "配置校验通过：%s\n", config.Name)
			fmt.Fprintf(command.OutOrStdout(), "字段数：%d\n", config.Fields.Len())
			fmt.Fprintf(command.OutOrStdout(), "表数：%d\n", config.Tables.Len())
			fmt.Fprintf(command.OutOrStdout(), "指标数：%d\n", config.Metrics.Len())
			fmt.Fprintf(command.OutOrStdout(), "校验数：%d\n", config.Validations.Len())
			return nil
		},
	}
}
