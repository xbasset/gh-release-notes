package releasenotes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xbasset/gh-release-notes/internal/gitx"
)

type LLMUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type CommitArtifactTrace struct {
	Index      int            `json:"index"`
	Commit     gitx.Commit    `json:"commit"`
	DiffStat   gitx.DiffStat  `json:"diff_stat"`
	PRNumber   string         `json:"pr_number,omitempty"`
	DurationMs int64          `json:"duration_ms"`
	Usage      LLMUsage       `json:"usage"`
	Artifact   CommitArtifact `json:"artifact"`
}

type SynthesisTrace struct {
	DurationMs int64    `json:"duration_ms"`
	Usage      LLMUsage `json:"usage"`
}

type AnalysisReport struct {
	SchemaVersion string    `json:"schema_version"`
	GeneratedAt   time.Time `json:"generated_at"`

	RepoRoot      string `json:"repo_root"`
	ProductName   string `json:"product_name"`
	Version       string `json:"version"`
	RevisionRange string `json:"revision_range"`
	TargetTag     string `json:"target_tag,omitempty"`

	LLMProvider string `json:"llm_provider"`
	LLMModel    string `json:"llm_model"`

	CommitsTotal    int                   `json:"commits_total"`
	CommitArtifacts []CommitArtifactTrace `json:"commit_artifacts"`
	Synthesis       SynthesisTrace        `json:"synthesis"`
}

func DefaultAnalysisReportPath(repoRoot, version string) string {
	// Keep it human-locatable and consistent across repos.
	// Example: <repo>/release-notes/v1.2.3.commit-artifacts.json
	filename := fmt.Sprintf("%s.commit-artifacts.json", sanitizeFilename(version))
	return filepath.Join(repoRoot, "release-notes", filename)
}

func WriteAnalysisReportJSON(path string, report AnalysisReport) error {
	if path == "" {
		return fmt.Errorf("empty analysis report path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func sanitizeFilename(s string) string {
	if s == "" {
		return "unknown"
	}
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			out = append(out, r)
		case r >= 'A' && r <= 'Z':
			out = append(out, r)
		case r >= '0' && r <= '9':
			out = append(out, r)
		case r == '.' || r == '-' || r == '_':
			out = append(out, r)
		default:
			out = append(out, '-')
		}
	}
	return string(out)
}
