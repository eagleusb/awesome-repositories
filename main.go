package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/eagleusb/awesome-repositories/internal/github"
	"github.com/eagleusb/awesome-repositories/internal/markdown"
	"github.com/eagleusb/awesome-repositories/internal/stars"
)

func main() {
	var opts github.Options
	flag.StringVar(&opts.Username, "username", "", "GitHub username")
	flag.IntVar(&opts.PageSize, "page-size", 100, "repositories per page (1-100)")
	flag.IntVar(&opts.Limit, "limit", 1000, "maximum repositories to fetch (0 for all)")
	flag.IntVar(&opts.Workers, "workers", 15, "concurrent page requests")
	flag.Parse()
	if opts.Username == "" || opts.PageSize < 1 || opts.PageSize > 100 || opts.Workers < 1 || opts.Limit < 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(opts); err != nil {
		log.Fatal(err)
	}
}

func run(opts github.Options) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	repos, err := github.Fetch(ctx, os.Getenv("GITHUB_TOKEN"), opts)
	if err != nil {
		return fmt.Errorf("fetch starred repositories: %w", err)
	}
	fmt.Printf("Fetched %d repositories\n", len(repos))
	return markdown.Write(".", stars.Classify(repos))
}
