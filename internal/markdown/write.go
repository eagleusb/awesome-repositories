// Package markdown renders the catalog as a README and one page per language.
package markdown

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/eagleusb/awesome-repositories/internal/stars"
)

const directory = "stars/byLanguage"

// Write generates the catalog under root.
func Write(root string, c stars.Catalog) error {
	dir := filepath.Join(root, directory)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create language directory: %w", err)
	}
	langs := languages(c)
	for _, lang := range langs {
		data := languagePage(lang.name, c.ByLanguage[lang.name])
		if err := os.WriteFile(filepath.Join(dir, lang.file), data, 0644); err != nil {
			return fmt.Errorf("write %s page: %w", lang.name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), index(c, langs), 0644); err != nil {
		return fmt.Errorf("write index: %w", err)
	}
	return nil
}

func index(c stars.Catalog, langs []language) []byte {
	var out bytes.Buffer
	out.WriteString("# awesome-repositories\n")
	if len(c.Recent) > 0 {
		out.WriteString("\n## Recently Updated Repositories\n\n")
		for _, r := range c.Recent {
			fmt.Fprintf(&out, "- [%s](%s) (%d stars) — updated %s UTC\n", r.FullName, r.URL, r.Stars, r.UpdatedAt.UTC().Format(time.DateTime))
		}
	}
	writeLanguages := func(list []language) {
		for _, l := range list {
			fmt.Fprintf(&out, "- [%s](%s/%s) (%d repositories, %.2f%%)\n", l.name, directory, l.file, l.count, float64(l.count)/float64(c.Total)*100)
		}
	}
	if n := min(5, len(langs)); n > 0 {
		top := slices.Clone(langs)
		slices.SortStableFunc(top, func(a, b language) int { return cmp.Compare(b.count, a.count) })
		fmt.Fprintf(&out, "\n## Top %d Languages\n", n)
		writeLanguages(top[:n])
	}
	out.WriteString("\n## All Languages\n")
	writeLanguages(langs)
	return out.Bytes()
}

func languagePage(name string, repos []stars.Repository) []byte {
	sorted := slices.Clone(repos)
	slices.SortFunc(sorted, func(a, b stars.Repository) int {
		return cmp.Or(alphabetical(a.Name, b.Name), strings.Compare(a.URL, b.URL))
	})
	var out bytes.Buffer
	fmt.Fprintf(&out, "## %s (%d repositories)\n", name, len(sorted))
	for _, r := range sorted {
		fmt.Fprintf(&out, "- [%s](%s) (%d stars) - %s\n", r.Name, r.URL, r.Stars, strings.TrimSpace(r.Description))
	}
	return out.Bytes()
}
