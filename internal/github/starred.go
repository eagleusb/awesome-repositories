package github

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/go-github/v93/github"
	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"

	"github.com/eagleusb/awesome-repositories/internal/stars"
)

// Options controls the account and bounds for a single fetch.
type Options struct {
	Username string
	PageSize int
	Limit    int
	Workers  int
}

func list(ctx context.Context, client *github.Client, opts Options) ([]stars.Repository, error) {
	limiter := rate.NewLimiter(rate.Every(200*time.Millisecond), 1)
	first, resp, err := page(ctx, client, limiter, opts, 1)
	if err != nil {
		return nil, err
	}
	// GitHub may omit the last link when it cannot compute a page count.
	last := max(1, resp.LastPage)
	if resp.LastPage == 0 {
		previous := 1
		for resp.NextPage != 0 && (opts.Limit == 0 || len(first) < opts.Limit) {
			if resp.NextPage <= previous {
				return nil, fmt.Errorf("pagination did not advance after page %d", previous)
			}
			previous = resp.NextPage
			var next []stars.Repository
			next, resp, err = page(ctx, client, limiter, opts, previous)
			if err != nil {
				return nil, err
			}
			first = append(first, next...)
		}
	}
	if opts.Limit > 0 {
		last = min(last, 1+(opts.Limit-1)/opts.PageSize)
	}
	// Keep API order even when later pages arrive first.
	pages := make([][]stars.Repository, last)
	pages[0] = first
	group, workerCtx := errgroup.WithContext(ctx)
	group.SetLimit(min(last, opts.Workers))
	for n := 2; n <= last && workerCtx.Err() == nil; n++ {
		group.Go(func() error {
			repos, _, err := page(workerCtx, client, limiter, opts, n)
			pages[n-1] = repos
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	repos := slices.Concat(pages...)
	if opts.Limit > 0 && len(repos) > opts.Limit {
		repos = repos[:opts.Limit]
	}
	return repos, nil
}

func page(ctx context.Context, client *github.Client, limiter *rate.Limiter, opts Options, n int) ([]stars.Repository, *github.Response, error) {
	query := &github.ActivityListStarredOptions{ListOptions: github.ListOptions{Page: n, PerPage: opts.PageSize}}
	for attempt := 1; ; attempt++ {
		if err := limiter.Wait(ctx); err != nil {
			return nil, nil, fmt.Errorf("wait for page %d: %w", n, err)
		}
		items, resp, err := client.Activity.ListStarred(ctx, opts.Username, query)
		if err != nil {
			if attempt >= 3 || (resp != nil && resp.StatusCode < 500 && resp.StatusCode != 429) {
				return nil, nil, fmt.Errorf("fetch page %d: %w", n, err)
			}
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
				continue
			}
		}
		repos := make([]stars.Repository, 0, len(items))
		for i, item := range items {
			if item == nil || item.Repository == nil {
				return nil, nil, fmt.Errorf("missing repository on page %d at index %d", n, i)
			}
			r := item.Repository
			if r.GetPrivate() || (r.GetVisibility() != "" && r.GetVisibility() != "public") {
				continue
			}
			if r.GetName() == "" {
				return nil, nil, fmt.Errorf("missing repository name on page %d at index %d", n, i)
			}
			repos = append(repos, stars.Repository{
				Name:        r.GetName(),
				FullName:    r.GetFullName(),
				URL:         r.GetHTMLURL(),
				Language:    r.GetLanguage(),
				Description: r.GetDescription(),
				Stars:       r.GetStargazersCount(),
				UpdatedAt:   r.GetUpdatedAt().Time,
			})
		}
		return repos, resp, nil
	}
}
