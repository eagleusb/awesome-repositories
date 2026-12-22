// Package github fetches starred repositories from GitHub.
package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	ghtransport "github.com/bored-engineer/github-conditional-http-transport"
	bboltstorage "github.com/bored-engineer/github-conditional-http-transport/bbolt"
	"github.com/google/go-github/v93/github"
	"go.etcd.io/bbolt"

	"github.com/eagleusb/awesome-repositories/internal/stars"
)

// Fetch uses a persistent conditional HTTP cache for repeated runs.
func Fetch(ctx context.Context, token string, opts Options) (repos []stars.Repository, err error) {
	if token == "" {
		return nil, errors.New("GITHUB_TOKEN environment variable is not set")
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("find cache directory: %w", err)
	}
	dir = filepath.Join(dir, "awesome-repositories")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create cache directory: %w", err)
	}
	cache, err := bboltstorage.Open(filepath.Join(dir, "cache.db"), 0600, &bbolt.Options{Timeout: 15 * time.Second}, nil)
	if err != nil {
		return nil, fmt.Errorf("open cache: %w", err)
	}
	defer func() { err = errors.Join(err, cache.DB.Close()) }()
	client, err := github.NewClient(github.WithHTTPClient(&http.Client{
		Transport: ghtransport.NewTransport(cache, http.DefaultTransport),
		Timeout:   15 * time.Second,
	}), github.WithAuthToken(token))
	if err != nil {
		return nil, fmt.Errorf("configure GitHub client: %w", err)
	}
	return list(ctx, client, opts)
}
