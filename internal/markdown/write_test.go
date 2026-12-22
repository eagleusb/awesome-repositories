package markdown

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eagleusb/awesome-repositories/internal/stars"
)

func TestWrite(t *testing.T) {
	root := t.TempDir()
	repos := []stars.Repository{
		{Name: "example", FullName: "org/example", URL: "https://github.com/org/example", Language: "C++", Stars: 7, UpdatedAt: time.Date(2026, 1, 1, 1, 0, 0, 0, time.FixedZone("east", 7200))},
		{Name: "one", Language: "C"}, {Name: "two", Language: "C#"},
		{Name: "three", Language: "Vim Script"}, {Name: "four", Language: "Vim script"},
	}
	if err := Write(root, stars.Classify(repos)); err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	index := read("README.md")
	for _, want := range []string{"## Recently Updated Repositories", "[org/example](https://github.com/org/example) (7 stars) — updated 2025-12-31 23:00:00 UTC", "## Top 5 Languages", "## All Languages", "20.00%"} {
		if !strings.Contains(index, want) {
			t.Errorf("missing %q in %s", want, index)
		}
	}
	for i, file := range []string{"cplusplus", "c", "csharp", "vimscript", "vimscript-2"} {
		path := directory + "/" + file + ".md"
		if !strings.Contains(index, "["+repos[i].Language+"]("+path+")") || !strings.Contains(read(path), "["+repos[i].Name+"]") {
			t.Errorf("incorrect page %s", path)
		}
	}
}

func TestEmptyIndex(t *testing.T) {
	if got := string(index(stars.Classify(nil), nil)); got != "# awesome-repositories\n\n## All Languages\n" {
		t.Errorf("unexpected empty index %q", got)
	}
}
