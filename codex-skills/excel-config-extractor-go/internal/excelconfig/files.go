package excelconfig

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// FindInputFiles resolves one workbook or a matching directory of workbooks.
func FindInputFiles(
	inputPath string,
	config *Config,
	patternOverride string,
	recursiveOverride *bool,
) ([]string, error) {
	absolute, err := filepath.Abs(inputPath)
	if err != nil {
		return nil, fmt.Errorf("resolve input path %q: %w", inputPath, err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return nil, fmt.Errorf("input file or folder does not exist: %s", inputPath)
	}
	patternText := defaultValue(patternOverride, defaultValue(config.Files.Pattern, `\.xlsx$`))
	pattern, err := regexp.Compile("(?i:" + patternText + ")")
	if err != nil {
		return nil, fmt.Errorf("compile file pattern %q: %w", patternText, err)
	}
	if !info.IsDir() {
		if !pattern.MatchString(filepath.Base(absolute)) {
			return []string{}, nil
		}
		return []string{absolute}, nil
	}

	recursive := config.Files.Recursive
	if recursiveOverride != nil {
		recursive = *recursiveOverride
	}
	exclusions := config.Files.Exclude
	if len(exclusions) == 0 {
		exclusions = FlexStrings{`^~\$`, `^\.~`}
	}
	excludePatterns := make([]*regexp.Regexp, 0, len(exclusions))
	for _, exclusion := range exclusions {
		compiled, err := regexp.Compile(exclusion)
		if err != nil {
			return nil, fmt.Errorf("compile file exclusion %q: %w", exclusion, err)
		}
		excludePatterns = append(excludePatterns, compiled)
	}
	excluded := func(name string) bool {
		for _, exclusion := range excludePatterns {
			if exclusion.MatchString(name) {
				return true
			}
		}
		return false
	}

	files := make([]string, 0)
	if recursive {
		err = filepath.WalkDir(absolute, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			name := entry.Name()
			if pattern.MatchString(name) && !excluded(name) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("scan input folder: %w", err)
		}
	} else {
		entries, readErr := os.ReadDir(absolute)
		if readErr != nil {
			return nil, fmt.Errorf("scan input folder: %w", readErr)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if pattern.MatchString(name) && !excluded(name) {
				files = append(files, filepath.Join(absolute, name))
			}
		}
	}
	sort.Strings(files)
	return files, nil
}
