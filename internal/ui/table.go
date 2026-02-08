package ui

import (
	"fmt"
	"os"
	"strings"

	gh "github.com/o8n/gh-tasklist/internal/github"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"golang.org/x/term"
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	cellStyle   = lipgloss.NewStyle()
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
)

func termWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 40 {
		return 120
	}
	return w
}

func truncate(s string, max int) string {
	if len([]rune(s)) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}

func reviewIcon(s gh.ReviewSummary) string {
	switch s.State {
	case gh.ReviewApproved:
		return fmt.Sprintf("✅ %d/%d", s.Approved, s.TotalRequired)
	case gh.ReviewPending:
		return fmt.Sprintf("🔄 %d/%d", s.Approved, s.TotalRequired)
	case gh.ReviewChangesRequested:
		return fmt.Sprintf("❌ %d/%d", s.Approved, s.TotalRequired)
	default:
		if s.TotalRequired > 0 {
			return fmt.Sprintf("⏳ 0/%d", s.TotalRequired)
		}
		return "⏳"
	}
}

func ciIcon(ci gh.CIStatus) string {
	switch ci {
	case gh.CISuccess:
		return "✅"
	case gh.CIFailure:
		return "❌"
	case gh.CIPending:
		return "🔄"
	default:
		return "⚪"
	}
}

func ageStr(pr gh.PullRequest) string {
	d := gh.AgeDays(pr.CreatedAt)
	if d == 0 {
		return "<1d"
	}
	return fmt.Sprintf("%dd", d)
}

func PrintMyPRs(prs []gh.PullRequest) {
	if len(prs) == 0 {
		fmt.Println(dimStyle.Render("No open pull requests found."))
		return
	}

	w := termWidth()
	titleMax := w - 70
	if titleMax < 20 {
		titleMax = 20
	}

	rows := make([][]string, len(prs))
	for i, pr := range prs {
		rs := pr.ReviewSummary()
		rows[i] = []string{
			pr.Repository,
			truncate(pr.Title, titleMax),
			reviewIcon(rs),
			ciIcon(pr.CIStatus),
			ageStr(pr),
		}
	}

	header := []string{"REPO", "TITLE", "REVIEW", "CI", "AGE"}
	printSection("MY PULL REQUESTS", header, rows)
}

func PrintReviewRequested(prs []gh.PullRequest) {
	if len(prs) == 0 {
		fmt.Println(dimStyle.Render("No review requests found."))
		return
	}

	w := termWidth()
	titleMax := w - 70
	if titleMax < 20 {
		titleMax = 20
	}

	rows := make([][]string, len(prs))
	for i, pr := range prs {
		rows[i] = []string{
			pr.Repository,
			truncate(pr.Title, titleMax),
			pr.Author,
			ciIcon(pr.CIStatus),
			ageStr(pr),
		}
	}

	header := []string{"REPO", "TITLE", "AUTHOR", "CI", "AGE"}
	printSection("REVIEW REQUESTED", header, rows)
}

func printSection(title string, header []string, rows [][]string) {
	fmt.Println()
	fmt.Println(headerStyle.Render(fmt.Sprintf(" %s", title)))

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
		Headers(header...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return cellStyle
		})

	for _, row := range rows {
		t.Row(row...)
	}

	fmt.Println(t)
	fmt.Println(dimStyle.Render(fmt.Sprintf(" %s", countSummary(rows))))
}

func countSummary(rows [][]string) string {
	n := len(rows)
	return fmt.Sprintf("%d item%s", n, plural(n))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// FormatURL formats a HN discussion URL for display
func FormatURL(number int, repo string) string {
	parts := strings.SplitN(repo, "/", 2)
	if len(parts) != 2 {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s/pull/%d", repo, number)
}
