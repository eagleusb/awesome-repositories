package markdown

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/eagleusb/awesome-repositories/internal/stars"
)

type language struct {
	name, file string
	count      int
}

func alphabetical(a, b string) int {
	return cmp.Or(strings.Compare(strings.ToLower(a), strings.ToLower(b)), strings.Compare(a, b))
}

// Assign paths once so the index and pages agree even for colliding names.
func languages(c stars.Catalog) []language {
	names := slices.Collect(maps.Keys(c.ByLanguage))
	slices.SortFunc(names, alphabetical)
	result := make([]language, 0, len(names))
	used := make(map[string]bool)
	for _, name := range names {
		base := slug(name)
		file := base + ".md"
		for i := 2; used[file]; i++ {
			file = fmt.Sprintf("%s-%d.md", base, i)
		}
		used[file] = true
		result = append(result, language{name, file, len(c.ByLanguage[name])})
	}
	return result
}

func slug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+':
			b.WriteString("plus")
		case r == '#':
			b.WriteString("sharp")
		}
	}
	return cmp.Or(b.String(), "language")
}
