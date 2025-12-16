package releasenotes

import (
	"fmt"
	"strings"
)

type CommitArtifact struct {
	SHA                 string   `json:"sha"`
	Category            string   `json:"category"`
	IntentSummary       string   `json:"intent_summary"`
	BehaviorBefore      string   `json:"behavior_before"`
	BehaviorAfter       string   `json:"behavior_after"`
	IsBreaking          bool     `json:"is_breaking"`
	TechnicalHighlights []string `json:"technical_highlights"`
	PRNumber            string   `json:"pr_number,omitempty"`
	FilesChanged        int      `json:"files_changed,omitempty"`
	Insertions          int      `json:"insertions,omitempty"`
	Deletions           int      `json:"deletions,omitempty"`
}

// Matches the Python formatter style enough to keep prompts stable.
func FormatArtifactsForSynthesis(artifacts []CommitArtifact) string {
	byCat := map[string][]CommitArtifact{}
	for _, a := range artifacts {
		cat := a.Category
		if cat == "" {
			cat = "other"
		}
		byCat[cat] = append(byCat[cat], a)
	}

	order := []string{"feature", "fix", "security", "performance", "refactor", "chore", "other"}
	var lines []string
	for _, cat := range order {
		items := byCat[cat]
		if len(items) == 0 {
			continue
		}
		lines = append(lines, fmt.Sprintf("### %s (%d commits)", strings.ToUpper(cat), len(items)))
		lines = append(lines, "")
		for _, it := range items {
			sha := it.SHA
			if len(sha) > 7 {
				sha = sha[:7]
			}
			marker := ""
			if it.IsBreaking {
				marker = " ⚠️ BREAKING"
			}
			lines = append(lines, fmt.Sprintf("- **[%s]** %s%s", sha, it.IntentSummary, marker))
			if it.BehaviorBefore != "" && it.BehaviorAfter != "" {
				lines = append(lines, fmt.Sprintf("  - Before: %s", it.BehaviorBefore))
				lines = append(lines, fmt.Sprintf("  - After: %s", it.BehaviorAfter))
			}
			if len(it.TechnicalHighlights) > 0 {
				for i := 0; i < len(it.TechnicalHighlights) && i < 2; i++ {
					lines = append(lines, fmt.Sprintf("  - Technical: %s", it.TechnicalHighlights[i]))
				}
			}
		}
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
