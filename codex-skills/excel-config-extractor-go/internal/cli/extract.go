package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/alexwoo79/duckdb-report/skill/excel-config-extractor-go/internal/excelconfig"
)

func newExtractCommand() *cobra.Command {
	var (
		configPath string
		inputPath  string
		outputPath string
		pattern    string
		recursive  bool
		limit      int
		strict     bool
		quiet      bool
	)
	command := &cobra.Command{
		Use:   "extract [--config config.yaml] --input <file-or-folder> [--output result.xlsx]",
		Short: "Extract and validate a batch of Excel workbooks",
		Args:  maximumArgs(3),
		RunE: func(command *cobra.Command, args []string) error {
			positional := append([]string{}, args...)
			if configPath == "" {
				if len(positional) == 0 {
					return &ExitError{Code: 2, Err: fmt.Errorf("missing config path")}
				}
				configPath = positional[0]
				positional = positional[1:]
			}
			if inputPath == "" {
				if len(positional) == 0 {
					return &ExitError{Code: 2, Err: fmt.Errorf("missing input file or folder")}
				}
				inputPath = positional[0]
				positional = positional[1:]
			}
			if outputPath == "" && len(positional) > 0 {
				outputPath = positional[0]
				positional = positional[1:]
			}
			if len(positional) > 0 {
				return &ExitError{Code: 2, Err: fmt.Errorf("too many positional arguments")}
			}

			config, err := excelconfig.ReadConfig(configPath)
			if err != nil {
				return err
			}
			validation := excelconfig.ValidateConfig(config)
			if !validation.Valid {
				fmt.Fprintln(command.ErrOrStderr(), "配置校验失败：")
				for _, issue := range validation.Errors {
					fmt.Fprintf(command.ErrOrStderr(), "- %s\n", issue)
				}
				return &ExitError{Code: 1, Err: fmt.Errorf("invalid config"), Silent: true}
			}

			var recursiveOverride *bool
			if command.Flags().Changed("recursive") {
				recursiveOverride = &recursive
			}
			patternOverride := ""
			if command.Flags().Changed("pattern") {
				patternOverride = pattern
			}
			files, err := excelconfig.FindInputFiles(
				inputPath,
				config,
				patternOverride,
				recursiveOverride,
			)
			if err != nil {
				return err
			}
			if len(files) == 0 {
				return fmt.Errorf("没有找到可处理的文件")
			}
			if command.Flags().Changed("limit") {
				if limit < 1 {
					limit = 1
				}
				if limit < len(files) {
					files = files[:limit]
				}
			}

			if outputPath == "" {
				baseDir := inputPath
				if info, statErr := os.Stat(inputPath); statErr == nil && !info.IsDir() {
					baseDir = filepath.Dir(inputPath)
				}
				outputPath = filepath.Join(
					baseDir,
					config.Name+"_"+time.Now().Format("20060102_150405")+".xlsx",
				)
			}
			if !strings.HasSuffix(strings.ToLower(outputPath), ".xlsx") {
				outputPath += ".xlsx"
			}
			outputDirectory := filepath.Dir(outputPath)
			if err := os.MkdirAll(outputDirectory, 0o755); err != nil {
				return fmt.Errorf("create output directory: %w", err)
			}

			configAbsolute, _ := filepath.Abs(configPath)
			inputAbsolute, _ := filepath.Abs(inputPath)
			fmt.Fprintf(command.ErrOrStderr(), "配置文件：%s\n", configAbsolute)
			fmt.Fprintf(command.ErrOrStderr(), "输入路径：%s\n", inputAbsolute)
			fmt.Fprintf(command.ErrOrStderr(), "待处理文件：%d\n", len(files))

			records := make([]excelconfig.OutputRecord, 0, len(files))
			for index, file := range files {
				if !quiet {
					fmt.Fprintf(command.ErrOrStderr(), "[%d/%d] %s\n", index+1, len(files), filepath.Base(file))
				}
				records = append(records, excelconfig.ProcessWorkbook(file, config))
			}
			if err := excelconfig.WriteXLSX(outputPath, records); err != nil {
				return err
			}
			info, err := os.Stat(outputPath)
			if err != nil || info.Size() == 0 {
				return fmt.Errorf("Excel 写入失败：%s", outputPath)
			}
			failedCount, err := excelconfig.FailedCount(records, config)
			if err != nil {
				return err
			}
			passedCount := len(records) - failedCount
			outputAbsolute, _ := filepath.Abs(outputPath)
			fmt.Fprintf(command.ErrOrStderr(), "处理完成：%d 行\n", len(records))
			fmt.Fprintf(command.ErrOrStderr(), "通过：%d\n", passedCount)
			fmt.Fprintf(command.ErrOrStderr(), "未通过：%d\n", failedCount)
			fmt.Fprintf(command.ErrOrStderr(), "输出文件：%s\n", outputAbsolute)

			if failedCount > 0 {
				fmt.Fprintln(command.ErrOrStderr(), "\n需要复核的文件：")
				fileColumn := outputColumn(config, "file_name")
				statusColumn := outputColumn(config, "status")
				noteColumn := outputColumn(config, "note")
				for _, record := range records {
					statusValue, _ := record.Value(statusColumn)
					okLabel := config.Output.StatusLabels.OK
					if okLabel == "" {
						okLabel = "通过"
					}
					if statusValue.String() == okLabel {
						continue
					}
					fileValue, _ := record.Value(fileColumn)
					noteValue, _ := record.Value(noteColumn)
					fmt.Fprintf(
						command.ErrOrStderr(),
						"- %s: %s — %s\n",
						fileValue.String(),
						statusValue.String(),
						noteValue.String(),
					)
				}
			}
			if strict && failedCount > 0 {
				return &ExitError{Code: 2, Err: fmt.Errorf("validation failed"), Silent: true}
			}
			return nil
		},
	}
	command.Flags().StringVar(&configPath, "config", "", "YAML extraction configuration")
	command.Flags().StringVar(&inputPath, "input", "", "input workbook or folder")
	command.Flags().StringVar(&outputPath, "output", "", "output XLSX file")
	command.Flags().StringVar(&pattern, "pattern", "", "override the configured file regex")
	command.Flags().BoolVar(&recursive, "recursive", false, "recursively scan subfolders")
	command.Flags().IntVar(&limit, "limit", 0, "process only the first N files")
	command.Flags().BoolVar(&strict, "strict", false, "exit with code 2 when any record fails")
	command.Flags().BoolVar(&quiet, "quiet", false, "hide per-file progress lines")
	return command
}

func outputColumn(config *excelconfig.Config, technicalName string) string {
	if label, ok := config.Output.Labels.Values[technicalName]; ok && label != "" {
		return label
	}
	return technicalName
}
