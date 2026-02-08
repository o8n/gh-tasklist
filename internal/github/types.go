package github

import (
	"time"

	"github.com/shurcooL/githubv4"
)

type PullRequest struct {
	Number     int
	Title      string
	URL        string
	CreatedAt  time.Time
	Author     string
	Repository string
	Reviews    []Review
	CIStatus   CIStatus
	ReviewReqs int
}

type Review struct {
	Author string
	State  githubv4.PullRequestReviewState
}

type CIStatus int

const (
	CINone CIStatus = iota
	CIPending
	CISuccess
	CIFailure
)

type ReviewSummary struct {
	Approved         int
	ChangesRequested int
	TotalRequired    int
	State            ReviewState
}

type ReviewState int

const (
	ReviewWaiting ReviewState = iota
	ReviewPending
	ReviewApproved
	ReviewChangesRequested
)

func (pr *PullRequest) ReviewSummary() ReviewSummary {
	approved := 0
	changesRequested := false
	seen := map[string]githubv4.PullRequestReviewState{}

	// Keep only the latest review per author
	for _, r := range pr.Reviews {
		seen[r.Author] = r.State
	}

	for _, state := range seen {
		switch state {
		case githubv4.PullRequestReviewStateApproved:
			approved++
		case githubv4.PullRequestReviewStateChangesRequested:
			changesRequested = true
		}
	}

	total := len(seen)
	if pr.ReviewReqs > total {
		total = pr.ReviewReqs
	}

	var s ReviewState
	switch {
	case changesRequested:
		s = ReviewChangesRequested
	case approved > 0 && approved >= total:
		s = ReviewApproved
	case approved > 0:
		s = ReviewPending
	default:
		s = ReviewWaiting
	}

	return ReviewSummary{
		Approved:         approved,
		ChangesRequested: boolToInt(changesRequested),
		TotalRequired:    total,
		State:            s,
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
