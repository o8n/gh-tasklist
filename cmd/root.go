package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/o8n/gh-tasklist/internal/config"
	gh "github.com/o8n/gh-tasklist/internal/github"
	"github.com/o8n/gh-tasklist/internal/ui"
	"github.com/spf13/cobra"
)

var (
	repoFlag   string
	configFlag string
)

var rootCmd = &cobra.Command{
	Use:   "gh-tasklist",
	Short: "Check your GitHub tasks across multiple repositories",
	Long:  "A CLI tool to see your open PRs, review requests, and CI status across GitHub repositories.",
	RunE:  runRoot,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&repoFlag, "repo", "", "Filter by specific repository (owner/name)")
	rootCmd.PersistentFlags().StringVar(&configFlag, "config", "", "Path to config file")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func loadRepoFilter() (map[string]bool, error) {
	if repoFlag != "" {
		return map[string]bool{repoFlag: true}, nil
	}

	cfg, err := config.Load(configFlag)
	if err != nil {
		return nil, err
	}
	if cfg == nil || len(cfg.Repos) == 0 {
		return nil, nil
	}

	m := make(map[string]bool, len(cfg.Repos))
	for _, r := range cfg.Repos {
		m[r] = true
	}
	return m, nil
}

func filterPRs(prs []gh.PullRequest, repos map[string]bool) []gh.PullRequest {
	if repos == nil {
		return prs
	}
	var filtered []gh.PullRequest
	for _, pr := range prs {
		if repos[pr.Repository] {
			filtered = append(filtered, pr)
		}
	}
	return filtered
}

func runRoot(cmd *cobra.Command, args []string) error {
	client, err := gh.NewClient()
	if err != nil {
		return err
	}

	repos, err := loadRepoFilter()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	ctx := context.Background()
	prs, err := client.SearchMyPRs(ctx, repoFlag)
	if err != nil {
		return fmt.Errorf("failed to fetch PRs: %w", err)
	}

	ui.PrintMyPRs(filterPRs(prs, repos))
	return nil
}
