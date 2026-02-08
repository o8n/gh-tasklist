# gh-tasklist

A CLI tool to check your GitHub tasks (open PRs, review requests, CI status) across multiple repositories at a glance.

## Features

- List your open pull requests across all repositories
- Show PRs where your review is requested
- Display review status, CI status, and age for each PR
- Filter by specific repository with `--repo`
- Optional config file for repository filtering

## Installation

```bash
go install github.com/o8n/gh-tasklist@latest
```

Or download from [Releases](https://github.com/o8n/gh-tasklist/releases).

### Prerequisites

- [GitHub CLI (`gh`)](https://cli.github.com/) installed and authenticated, **or**
- `GITHUB_TOKEN` environment variable set

## Usage

```bash
# Show your open PRs
gh-tasklist

# Show PRs where your review is requested
gh-tasklist reviews

# Filter by repository
gh-tasklist --repo owner/repo

# Use a config file
gh-tasklist --config ~/.config/gh-tasklist/config.yaml
```

### Output

```
 MY PULL REQUESTS
┌──────────────┬──────────────────────────────┬────────┬──┬───┐
│ REPO         │ TITLE                        │ REVIEW │CI│AGE│
├──────────────┼──────────────────────────────┼────────┼──┼───┤
│ org/backend  │ Fix auth token refresh       │ ✅ 2/2 │✅│2d │
│ org/frontend │ Add dark mode toggle         │ 🔄 1/2 │❌│5d │
│ org/api      │ Rate limiting middleware     │ ⏳ 0/1 │✅│1d │
└──────────────┴──────────────────────────────┴────────┴──┴───┘
```

### Status Icons

| Icon | Meaning |
|------|---------|
| ✅ | Approved / CI Success |
| 🔄 | Pending review / CI Running |
| ❌ | Changes requested / CI Failure |
| ⏳ | Waiting for review |
| ⚪ | No CI checks |

## Configuration (Optional)

Create `~/.config/gh-tasklist/config.yaml`:

```yaml
repos:
  - org/backend
  - org/frontend
  - org/api
```

When a config file is present, only PRs from listed repositories are shown.

## License

MIT
