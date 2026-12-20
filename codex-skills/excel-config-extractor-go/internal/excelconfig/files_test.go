package excelconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindInputFilesHonorsPatternExclusionAndRecursion(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, name := range []string{
		"a.xlsx",
		"b.XLSX",
		"~$temp.xlsx",
		"notes.txt",
		filepath.Join("nested", "c.xlsx"),
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	config := &Config{
		SchemaVersion: "1",
		Name:          "files",
		Files:         FileConfig{Pattern: `\.xlsx$`},
	}

	topLevel, err := FindInputFiles(root, config, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(topLevel) != 2 {
		t.Fatalf("top-level files = %#v", topLevel)
	}
	if strings.HasSuffix(topLevel[0], "~$temp.xlsx") ||
		strings.HasSuffix(topLevel[1], "~$temp.xlsx") {
		t.Fatalf("temporary file was not excluded: %#v", topLevel)
	}

	recursive, err := FindInputFiles(root, config, "", ptr(true))
	if err != nil {
		t.Fatal(err)
	}
	if len(recursive) != 3 {
		t.Fatalf("recursive files = %#v", recursive)
	}

	single, err := FindInputFiles(filepath.Join(root, "a.xlsx"), config, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(single) != 1 || single[0] != filepath.Join(root, "a.xlsx") {
		t.Fatalf("single file = %#v", single)
	}

	override, err := FindInputFiles(root, config, `\.txt$`, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(override) != 1 || filepath.Base(override[0]) != "notes.txt" {
		t.Fatalf("pattern override = %#v", override)
	}
}
