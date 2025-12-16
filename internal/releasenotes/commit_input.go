package releasenotes

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/xbasset/gh-release-notes/internal/gitx"
)

type CommitInput struct {
	Commit   gitx.Commit
	DiffStat gitx.DiffStat
	PRNumber string
}

var prNumberRe = regexp.MustCompile(`\(#(\d+)\)\s*$`)

func ExtractPRNumber(subject string) string {
	m := prNumberRe.FindStringSubmatch(subject)
	if len(m) >= 2 {
		return m[1]
	}
	return ""
}

func BuildCommitArtifactPrompt(ci CommitInput) string {
	c := ci.Commit
	s := ci.DiffStat

	lines := []string{
		"You are classifying a single git commit for release notes.",
		"Return a JSON object that matches the provided schema.",
		"",
		"## Commit",
		fmt.Sprintf("- sha: %s", c.ShortSHA),
		fmt.Sprintf("- subject: %s", c.Subject),
	}
	if ci.PRNumber != "" {
		lines = append(lines, fmt.Sprintf("- pr_number: %s", ci.PRNumber))
	}
	if c.Body != "" {
		body := strings.TrimSpace(c.Body)
		if len(body) > 1200 {
			body = body[:1200] + "…"
		}
		lines = append(lines, "- body:")
		lines = append(lines, indent(body, "  "))
	}
	lines = append(lines,
		"",
		"## Diff Stats",
		fmt.Sprintf("- files_changed: %d", s.FilesChanged),
		fmt.Sprintf("- insertions: %d", s.Insertions),
		fmt.Sprintf("- deletions: %d", s.Deletions),
		"",
		"## Instructions",
		"Classify category using conventional-commit intent and user-facing impact.",
		"Set is_breaking=true if the commit is a breaking change (including BREAKING CHANGE footer or conventional-commit '!').",
		"Write intent_summary as a short sentence describing user-visible change.",
		"Use behavior_before/behavior_after when the change modifies behavior users would notice; otherwise leave them empty strings.",
		"Provide up to 5 technical_highlights as short bullet-like phrases.",
	)

	return strings.Join(lines, "\n")
}

func indent(s, prefix string) string {
	parts := strings.Split(s, "\n")
	for i := range parts {
		parts[i] = prefix + parts[i]
	}
	return strings.Join(parts, "\n")
}
