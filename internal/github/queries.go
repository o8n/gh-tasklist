package github

import (
	"context"
	"fmt"
	"time"

	"github.com/shurcooL/githubv4"
)

type searchQuery struct {
	Search struct {
		Nodes []struct {
			PullRequest struct {
				Number    githubv4.Int
				Title     githubv4.String
				URL       githubv4.URI
				CreatedAt githubv4.DateTime
				Author    struct {
					Login githubv4.String
				} `graphql:"author"`
				Repository struct {
					NameWithOwner githubv4.String
				}
				ReviewRequests struct {
					TotalCount githubv4.Int
				} `graphql:"reviewRequests(first: 0)"`
				Reviews struct {
					Nodes []struct {
						Author struct {
							Login githubv4.String
						}
						State githubv4.PullRequestReviewState
					}
				} `graphql:"reviews(last: 20)"`
				Commits struct {
					Nodes []struct {
						Commit struct {
							StatusCheckRollup struct {
								State githubv4.StatusState
							}
						}
					}
				} `graphql:"commits(last: 1)"`
			} `graphql:"... on PullRequest"`
		}
	} `graphql:"search(query: $query, type: ISSUE, first: 50)"`
}

func (c *Client) SearchMyPRs(ctx context.Context, repo string) ([]PullRequest, error) {
	query := "is:pr author:@me is:open archived:false"
	if repo != "" {
		query += fmt.Sprintf(" repo:%s", repo)
	}
	return c.searchPRs(ctx, query)
}

func (c *Client) SearchReviewRequested(ctx context.Context, repo string) ([]PullRequest, error) {
	query := "is:pr review-requested:@me is:open archived:false"
	if repo != "" {
		query += fmt.Sprintf(" repo:%s", repo)
	}
	return c.searchPRs(ctx, query)
}

func (c *Client) searchPRs(ctx context.Context, query string) ([]PullRequest, error) {
	var q searchQuery
	vars := map[string]interface{}{
		"query": githubv4.String(query),
	}

	if err := c.gql.Query(ctx, &q, vars); err != nil {
		return nil, fmt.Errorf("GraphQL query failed: %w", err)
	}

	var prs []PullRequest
	for _, node := range q.Search.Nodes {
		pr := node.PullRequest

		var reviews []Review
		for _, r := range pr.Reviews.Nodes {
			reviews = append(reviews, Review{
				Author: string(r.Author.Login),
				State:  r.State,
			})
		}

		ci := CINone
		if len(pr.Commits.Nodes) > 0 {
			switch pr.Commits.Nodes[0].Commit.StatusCheckRollup.State {
			case githubv4.StatusStateSuccess:
				ci = CISuccess
			case githubv4.StatusStateFailure, githubv4.StatusStateError:
				ci = CIFailure
			case githubv4.StatusStatePending, githubv4.StatusStateExpected:
				ci = CIPending
			}
		}

		prs = append(prs, PullRequest{
			Number:     int(pr.Number),
			Title:      string(pr.Title),
			URL:        pr.URL.String(),
			CreatedAt:  pr.CreatedAt.Time,
			Author:     string(pr.Author.Login),
			Repository: string(pr.Repository.NameWithOwner),
			Reviews:    reviews,
			ReviewReqs: int(pr.ReviewRequests.TotalCount),
			CIStatus:   ci,
		})
	}

	return prs, nil
}

func AgeDays(t time.Time) int {
	return int(time.Since(t).Hours() / 24)
}
