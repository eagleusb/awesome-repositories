// Package stars groups and ranks starred repositories.
package stars

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// Repository contains the metadata used by the catalog.
type Repository struct {
	Name        string
	FullName    string
	URL         string
	Language    string
	Description string
	Stars       int
	UpdatedAt   time.Time
}

// Catalog indexes the same collection by language and update time.
type Catalog struct {
	ByLanguage map[string][]Repository
	Recent     []Repository
	Total      int
}

// Classify groups repositories and selects the five most recently updated.
func Classify(repos []Repository) Catalog {
	c := Catalog{ByLanguage: make(map[string][]Repository)}
	// New stars can shift page boundaries while requests are in flight.
	seen := make(map[string]bool, len(repos))
	for _, r := range repos {
		if r.URL != "" {
			if seen[r.URL] {
				continue
			}
			seen[r.URL] = true
		}
		c.Total++
		if strings.EqualFold(r.Language, "Vim Script") {
			r.Language = "Vim Script"
		}
		r.Language = cmp.Or(r.Language, "Unknown")
		r.Description = cmp.Or(r.Description, "Unknown")
		r.FullName = cmp.Or(r.FullName, r.Name)
		c.ByLanguage[r.Language] = append(c.ByLanguage[r.Language], r)
		if !r.UpdatedAt.IsZero() {
			c.Recent = append(c.Recent, r)
		}
	}
	slices.SortFunc(c.Recent, func(a, b Repository) int {
		return cmp.Or(b.UpdatedAt.Compare(a.UpdatedAt), strings.Compare(a.FullName, b.FullName), strings.Compare(a.URL, b.URL))
	})
	c.Recent = slices.Clone(c.Recent[:min(5, len(c.Recent))])
	return c
}
