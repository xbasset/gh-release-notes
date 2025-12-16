package releasenotes

import (
	"fmt"
	"strings"
)

func RenderMarkdown(note ReleaseNote) string {
	var lines []string
	h := note.Header
	title := h.Title
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("%s %s", h.ProductName, h.Version)
	}
	lines = append(lines, fmt.Sprintf("# %s", title))
	lines = append(lines, "")
	status := strings.TrimSpace(h.Status)
	if status == "" {
		status = "GA"
	}
	lines = append(lines, fmt.Sprintf("%s • %s • %s", h.ReleaseDate, status, h.Version))
	lines = append(lines, "")
	if strings.TrimSpace(h.Theme) != "" {
		lines = append(lines, fmt.Sprintf("*%s*", h.Theme))
		lines = append(lines, "")
	}
	lines = append(lines, "")

	if len(note.TLDR) > 0 {
		lines = append(lines, "## TL;DR")
		lines = append(lines, "")
		for _, b := range note.TLDR {
			lines = append(lines, fmt.Sprintf("- **What**: %s", strings.TrimSpace(b.What)))
			lines = append(lines, fmt.Sprintf("  - **Why it matters**: %s", strings.TrimSpace(b.Why)))
			lines = append(lines, fmt.Sprintf("  - **Action required**: %s", strings.TrimSpace(b.Action)))
		}
		lines = append(lines, "")
	}

	if len(note.WhatsNew) > 0 {
		lines = append(lines, "## What’s new")
		lines = append(lines, "")
		for _, item := range note.WhatsNew {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("- %s", item))
		}
		lines = append(lines, "")
	}

	if len(note.BehaviorChanges) > 0 {
		lines = append(lines, "## Behavior changes")
		lines = append(lines, "")
		for _, bc := range note.BehaviorChanges {
			before := strings.TrimSpace(bc.Before)
			after := strings.TrimSpace(bc.After)
			if before == "" && after == "" {
				continue
			}
			if before != "" {
				lines = append(lines, fmt.Sprintf("- **Before**: %s", before))
			}
			if after != "" {
				lines = append(lines, fmt.Sprintf("  - **After**: %s", after))
			}
			if strings.TrimSpace(bc.Notes) != "" {
				lines = append(lines, fmt.Sprintf("  - **Notes**: %s", strings.TrimSpace(bc.Notes)))
			}
		}
		lines = append(lines, "")
	}

	if len(note.MigrationSteps) > 0 {
		lines = append(lines, "## Migration / How to use")
		lines = append(lines, "")
		for i, step := range note.MigrationSteps {
			step = strings.TrimSpace(step)
			if step == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, step))
		}
		lines = append(lines, "")
	}

	if len(note.Snippets) > 0 {
		lines = append(lines, "## Copy/paste snippets")
		lines = append(lines, "")
		for _, snip := range note.Snippets {
			snip = strings.TrimSpace(snip)
			if snip == "" {
				continue
			}
			lines = append(lines, "```")
			lines = append(lines, snip)
			lines = append(lines, "```")
			lines = append(lines, "")
		}
		lines = append(lines, "")
	}

	if len(note.Compatibility) > 0 {
		lines = append(lines, "## Compatibility")
		lines = append(lines, "")
		for _, item := range note.Compatibility {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("- %s", item))
		}
		lines = append(lines, "")
	}

	if len(note.Rollout) > 0 {
		lines = append(lines, "## Rollout")
		lines = append(lines, "")
		for _, item := range note.Rollout {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("- %s", item))
		}
		lines = append(lines, "")
	}

	if len(note.Deprecations) > 0 {
		lines = append(lines, "## Deprecations & Breaking changes")
		lines = append(lines, "")
		for _, d := range note.Deprecations {
			what := strings.TrimSpace(d.What)
			if what == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("### %s", what))
			lines = append(lines, "")
			if strings.TrimSpace(d.Reason) != "" {
				lines = append(lines, fmt.Sprintf("**Reason**: %s", strings.TrimSpace(d.Reason)))
				lines = append(lines, "")
			}
			if strings.TrimSpace(d.Migration) != "" {
				lines = append(lines, fmt.Sprintf("**Migration**: %s", strings.TrimSpace(d.Migration)))
				lines = append(lines, "")
			}
		}
		lines = append(lines, "")
	}

	if len(note.Notes) > 0 {
		lines = append(lines, "## Notes")
		lines = append(lines, "")
		for _, item := range note.Notes {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("- %s", item))
		}
		lines = append(lines, "")
	}

	if len(note.Links) > 0 {
		lines = append(lines, "## Links")
		lines = append(lines, "")
		for _, l := range note.Links {
			label := strings.TrimSpace(l.Label)
			url := strings.TrimSpace(l.URL)
			if label == "" || url == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("- [%s](%s)", label, url))
		}
		lines = append(lines, "")
	}

	m := note.Metadata
	lines = append(lines, "---")
	meta := fmt.Sprintf("*%d commits, %d analyzed", m.CommitCount, m.AnalyzedCount)
	if m.LLMProvider != "" {
		meta += fmt.Sprintf(" • Generated with %s/%s", m.LLMProvider, m.LLMModel)
	}
	meta += "*"
	lines = append(lines, meta)

	return strings.Join(lines, "\n")
}
