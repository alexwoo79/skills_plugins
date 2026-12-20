package excelconfig

import (
	"strings"
)

// InspectWorkbook returns non-empty cells from one worksheet, optionally
// filtered by text content and maximum row.
func InspectWorkbook(
	path string,
	selector SheetSelector,
	contains string,
	maxRow int,
) ([]Cell, error) {
	cells, err := ReadWorkbook(path, selector)
	if err != nil {
		return nil, err
	}
	filtered := make([]Cell, 0, len(cells))
	for _, cell := range cells {
		if maxRow > 0 && cell.Row > maxRow {
			continue
		}
		if contains != "" &&
			(cell.Character == nil || !strings.Contains(*cell.Character, contains)) {
			continue
		}
		filtered = append(filtered, cell)
	}
	return filtered, nil
}
