package cmd

import (
	"context"
	"fmt"

	gh "github.com/o8n/gh-tasklist/internal/github"
	"github.com/o8n/gh-tasklist/internal/ui"
	"github.com/spf13/cobra"
)

var reviewsCmd = &cobra.Command{
	Use:   "reviews",
	Short: "Show pull requests where your review is requested",
	RunE:  runReviews,
}

func init() {
	rootCmd.AddCommand(reviewsCmd)
}

func runReviews(cmd *cobra.Command, args []string) error {
	client, err := gh.NewClient()
	if err != nil {
		return err
	}

	repos, err := loadRepoFilter()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	ctx := context.Background()
	prs, err := client.SearchReviewRequested(ctx, repoFlag)
	if err != nil {
		return fmt.Errorf("failed to fetch review requests: %w", err)
	}

	ui.PrintReviewRequested(filterPRs(prs, repos))
	return nil
}
