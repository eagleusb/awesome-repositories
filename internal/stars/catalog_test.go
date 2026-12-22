package stars

import (
	"slices"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	var repos []Repository
	for i, name := range []string{"old", "b", "a", "third", "second", "first", "missing"} {
		r := Repository{Name: name}
		if i != 6 {
			r.UpdatedAt = time.Unix([]int64{1, 2, 2, 3, 4, 5}[i], 0)
		}
		repos = append(repos, r)
	}
	c := Classify(repos)
	var got []string
	for _, r := range c.Recent {
		got = append(got, r.Name)
	}
	if !slices.Equal(got, []string{"first", "second", "third", "a", "b"}) {
		t.Fatalf("recent = %v", got)
	}
	if len(c.ByLanguage["Unknown"]) != 7 || repos[0].Name != "old" {
		t.Fatal("classification lost or reordered input")
	}
	if len(Classify(repos[5:]).Recent) != 1 {
		t.Fatal("missing timestamp included")
	}
}

func TestOverlappingPagesAndLanguageAliases(t *testing.T) {
	first := Repository{Language: "Vim Script", URL: "https://github.com/a/editor", UpdatedAt: time.Unix(1, 0)}
	second := Repository{Language: "Vim script", URL: "https://github.com/b/editor", UpdatedAt: time.Unix(2, 0)}
	c := Classify([]Repository{first, first, second})
	if c.Total != 2 || len(c.ByLanguage["Vim Script"]) != 2 || len(c.Recent) != 2 {
		t.Fatalf("unexpected catalog: %+v", c)
	}
}
