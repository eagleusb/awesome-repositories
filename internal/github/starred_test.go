package github

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-github/v93/github"
)

func TestList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", `<https://api.github.com/users/demo/starred?page=4>; rel="last"`)
		p := r.URL.Query().Get("page")
		switch p {
		case "1", "2", "3":
			fmt.Fprintf(w, `[{"starred_at":"2020-01-01T00:00:00Z","repo":{"name":"%sa","updated_at":"2026-03-01T00:00:00Z"}},{"repo":{"name":"%sb"}}]`, p, p)
		default:
			t.Errorf("unexpected page %q", p)
			http.Error(w, "bad page", 400)
		}
	}))
	defer server.Close()
	client, err := github.NewClient(github.WithURLs(&server.URL, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{1, 5} {
		repos, err := list(t.Context(), client, Options{Username: "demo", PageSize: 2, Workers: 2, Limit: limit})
		if err != nil {
			t.Fatal(err)
		}
		if len(repos) != limit {
			t.Fatalf("got %d, want %d", len(repos), limit)
		}
		for i, r := range repos {
			if r.Name != []string{"1a", "1b", "2a", "2b", "3a"}[i] {
				t.Fatalf("unexpected page order: %v", repos)
			}
		}
		if repos[0].UpdatedAt.Format(time.DateOnly) != "2026-03-01" {
			t.Fatal("incorrect update timestamp")
		}
	}
}

func TestListRejectsPartialResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			w.Header().Set("Link", `<https://api.github.com/users/demo/starred?page=2>; rel="last"`)
			fmt.Fprint(w, `[{"repo":{"name":"first"}}]`)
			return
		}
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer server.Close()
	client, err := github.NewClient(github.WithURLs(&server.URL, nil))
	if err != nil {
		t.Fatal(err)
	}
	repos, err := list(t.Context(), client, Options{Username: "demo", PageSize: 1, Workers: 1})
	if err == nil || repos != nil {
		t.Fatalf("expected fetch failure, got %v, %v", repos, err)
	}
}

func TestListFollowsNextWithoutLast(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "1":
			w.Header().Set("Link", `<https://api.github.com/users/demo/starred?page=2>; rel="next"`)
			fmt.Fprint(w, `[{"repo":{"private":true}},{"repo":{"visibility":"internal"}}]`)
		case "2":
			fmt.Fprint(w, `[{"repo":{"name":"public","visibility":"public"}}]`)
		default:
			http.Error(w, "bad page", 400)
		}
	}))
	defer server.Close()
	client, err := github.NewClient(github.WithURLs(&server.URL, nil))
	if err != nil {
		t.Fatal(err)
	}
	repos, err := list(t.Context(), client, Options{Username: "demo", PageSize: 2, Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 || repos[0].Name != "public" {
		t.Fatalf("unexpected public repositories: %v", repos)
	}
}

func TestListRejectsMissingRepository(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"repo":null}]`)
	}))
	defer server.Close()
	client, err := github.NewClient(github.WithURLs(&server.URL, nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := list(t.Context(), client, Options{Username: "demo", PageSize: 1, Workers: 1}); err == nil {
		t.Fatal("accepted a missing repository")
	}
}
