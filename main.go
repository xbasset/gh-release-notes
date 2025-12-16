package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/xbasset/gh-release-notes/internal/ghapi"
	"github.com/xbasset/gh-release-notes/internal/gitx"
	"github.com/xbasset/gh-release-notes/internal/openai"
	"github.com/xbasset/gh-release-notes/internal/releasenotes"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

// For more examples of using go-gh, see:
// https://github.com/cli/go-gh/blob/trunk/example_gh_test.go

func run(args []string) error {
	// Overall timeout must cover multiple OpenAI calls (per-commit + synthesis).
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	// Minimal CLI (will expand as features are added)
	tag := ""
	prevTag := ""
	rangeSpec := ""
	apply := false
	draft := false
	prerelease := false
	format := "markdown"
	model := "gpt-5.1-2025-11-13"
	openAIKeyEnv := "OPENAI_API_KEY"
	targetTag := ""
	analysisJSONPath := ""
	uploadAnalysisAsset := false
	analysisWasTemp := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--help", "-h":
			printUsage()
			return nil
		case "--tag":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --tag")
			}
			tag = args[i]
		case "--prev-tag":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --prev-tag")
			}
			prevTag = args[i]
		case "--range":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --range")
			}
			rangeSpec = args[i]
		case "--apply":
			apply = true
		case "--draft":
			draft = true
		case "--prerelease":
			prerelease = true
		case "--format":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --format")
			}
			format = args[i]
		case "--model":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --model")
			}
			model = args[i]
		case "--openai-key-env":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --openai-key-env")
			}
			openAIKeyEnv = args[i]
		case "--analysis-json":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing value for --analysis-json")
			}
			analysisJSONPath = args[i]
		case "--upload-analysis-asset":
			uploadAnalysisAsset = true
		default:
			return fmt.Errorf("unknown argument: %s", args[i])
		}
	}

	repoRoot, err := gitx.RepositoryRoot(ctx)
	if err != nil {
		return fmt.Errorf("not a git repository (or git unavailable): %w", err)
	}
	productName := filepath.Base(repoRoot)

	if rangeSpec == "" {
		tags, err := gitx.ListTagsByDate(ctx)
		if err != nil {
			return fmt.Errorf("failed to list tags: %w", err)
		}
		if len(tags) == 0 {
			return fmt.Errorf("no git tags found; create a tag (e.g. v0.1.0) and retry")
		}

		latest := tags[len(tags)-1].Name
		if tag != "" {
			latest = tag
		}
		targetTag = latest

		var previous string
		if prevTag != "" {
			previous = prevTag
		} else {
			if p, ok := gitx.PreviousTag(tags, latest); ok {
				previous = p.Name
			}
		}

		if previous != "" {
			rangeSpec = fmt.Sprintf("%s..%s", previous, latest)
		} else {
			root, err := gitx.RootCommit(ctx)
			if err != nil {
				return fmt.Errorf("failed to determine root commit: %w", err)
			}
			rangeSpec = fmt.Sprintf("%s..%s", root, latest)
		}
	}

	// Derive a reasonable version default from the end of the range.
	version := rangeSpec
	if strings.Contains(rangeSpec, "..") {
		parts := strings.Split(rangeSpec, "..")
		version = parts[len(parts)-1]
	}
	if targetTag == "" && apply {
		targetTag = version
	}
	if uploadAnalysisAsset && !apply {
		return fmt.Errorf("--upload-analysis-asset requires --apply (needs a GitHub Release/tag to attach to)")
	}

	commits, err := gitx.ListCommitsInRange(ctx, rangeSpec)
	if err != nil {
		return fmt.Errorf("failed to list commits for %q: %w", rangeSpec, err)
	}
	if len(commits) == 0 {
		return fmt.Errorf("no commits found for range %q", rangeSpec)
	}

	fmt.Printf("range: %s\n", rangeSpec)
	fmt.Printf("commits: %d\n", len(commits))

	// Build per-commit inputs (diff stats + PR number); LLM integration comes next.
	inputs := make([]releasenotes.CommitInput, 0, len(commits))
	for idx, c := range commits {
		fmt.Fprintf(os.Stderr, "[%d/%d] diffstat %s...\n", idx+1, len(commits), c.ShortSHA)
		statCtx, statCancel := context.WithTimeout(ctx, 30*time.Second)
		stat, err := gitx.DiffStatForCommit(statCtx, c.SHA)
		statCancel()
		if err != nil {
			return fmt.Errorf("failed to compute diffstat for %s: %w", c.ShortSHA, err)
		}
		inputs = append(inputs, releasenotes.CommitInput{
			Commit:   c,
			DiffStat: stat,
			PRNumber: releasenotes.ExtractPRNumber(c.Subject),
		})
	}

	client, err := openai.NewFromEnv(openAIKeyEnv)
	if err != nil {
		return err
	}

	// Per-commit artifact extraction (in-memory, for later synthesis).
	artifacts := make([]releasenotes.CommitArtifact, 0, len(inputs))
	artifactTraces := make([]releasenotes.CommitArtifactTrace, 0, len(inputs))
	for idx, ci := range inputs {
		fmt.Fprintf(os.Stderr, "[%d/%d] analyze %s...\n", idx+1, len(inputs), ci.Commit.ShortSHA)
		var extracted struct {
			Category            string   `json:"category"`
			IsBreaking          bool     `json:"is_breaking"`
			IntentSummary       string   `json:"intent_summary"`
			BehaviorBefore      string   `json:"behavior_before"`
			BehaviorAfter       string   `json:"behavior_after"`
			TechnicalHighlights []string `json:"technical_highlights"`
		}

		userPrompt := releasenotes.BuildCommitArtifactPrompt(ci)
		callCtx, callCancel := context.WithTimeout(ctx, 3*time.Minute)
		started := time.Now()
		usage, err := client.CallJSONSchema(callCtx, openai.CallOptions{
			Model:        model,
			Temperature:  0.2,
			MaxTokens:    600,
			SchemaName:   "commit_artifact",
			Schema:       releasenotes.CommitArtifactSchema(),
			SystemPrompt: releasenotes.CommitArtifactSystemPrompt,
			UserPrompt:   userPrompt,
		}, &extracted)
		callCancel()
		if err != nil {
			return fmt.Errorf("commit %d/%d (%s) artifact extraction failed: %w", idx+1, len(inputs), ci.Commit.ShortSHA, err)
		}

		a := releasenotes.CommitArtifact{
			SHA:                 ci.Commit.ShortSHA,
			Category:            extracted.Category,
			IntentSummary:       extracted.IntentSummary,
			BehaviorBefore:      extracted.BehaviorBefore,
			BehaviorAfter:       extracted.BehaviorAfter,
			IsBreaking:          extracted.IsBreaking,
			TechnicalHighlights: extracted.TechnicalHighlights,
			PRNumber:            ci.PRNumber,
			FilesChanged:        ci.DiffStat.FilesChanged,
			Insertions:          ci.DiffStat.Insertions,
			Deletions:           ci.DiffStat.Deletions,
		}
		artifacts = append(artifacts, a)
		artifactTraces = append(artifactTraces, releasenotes.CommitArtifactTrace{
			Index:      idx + 1,
			Commit:     ci.Commit,
			DiffStat:   ci.DiffStat,
			PRNumber:   ci.PRNumber,
			DurationMs: time.Since(started).Milliseconds(),
			Usage: releasenotes.LLMUsage{
				InputTokens:  usage.InputTokens,
				OutputTokens: usage.OutputTokens,
				TotalTokens:  usage.TotalTokens,
			},
			Artifact: a,
		})
		fmt.Fprintf(
			os.Stderr,
			"[%d/%d] %s analyzed in %s (tokens in:%d out:%d total:%d)\n",
			idx+1,
			len(inputs),
			ci.Commit.ShortSHA,
			time.Since(started).Truncate(time.Millisecond),
			usage.InputTokens,
			usage.OutputTokens,
			usage.TotalTokens,
		)
		fmt.Fprintf(os.Stderr, "         category=%s breaking=%v\n", a.Category, a.IsBreaking)
		if a.IntentSummary != "" {
			fmt.Fprintf(os.Stderr, "         intent=%q\n", a.IntentSummary)
		}
		if a.BehaviorBefore != "" || a.BehaviorAfter != "" {
			if a.BehaviorBefore != "" {
				fmt.Fprintf(os.Stderr, "         before=%q\n", a.BehaviorBefore)
			}
			if a.BehaviorAfter != "" {
				fmt.Fprintf(os.Stderr, "         after=%q\n", a.BehaviorAfter)
			}
		}
		if len(a.TechnicalHighlights) > 0 {
			max := 3
			if len(a.TechnicalHighlights) < max {
				max = len(a.TechnicalHighlights)
			}
			for i := 0; i < max; i++ {
				fmt.Fprintf(os.Stderr, "         tech=%q\n", a.TechnicalHighlights[i])
			}
			if len(a.TechnicalHighlights) > max {
				fmt.Fprintf(os.Stderr, "         tech=… (%d more)\n", len(a.TechnicalHighlights)-max)
			}
		}
	}

	artifactsSummary := releasenotes.FormatArtifactsForSynthesis(artifacts)
	var synthesis releasenotes.ReleaseNoteSynthesis
	fmt.Fprintf(os.Stderr, "synthesizing release note...\n")
	synthCtx, synthCancel := context.WithTimeout(ctx, 5*time.Minute)
	synthStarted := time.Now()
	synthUsage, err := client.CallJSONSchema(synthCtx, openai.CallOptions{
		Model:        model,
		Temperature:  0.2,
		MaxTokens:    1200,
		SchemaName:   "release_note_synthesis",
		Schema:       releasenotes.ReleaseNoteSynthesisSchema(),
		SystemPrompt: releasenotes.ReleaseNoteSystemPrompt,
		UserPrompt:   releasenotes.BuildReleaseNoteSynthesisPrompt(productName, version, artifactsSummary),
	}, &synthesis)
	synthCancel()
	if err != nil {
		return fmt.Errorf("release note synthesis failed: %w", err)
	}
	fmt.Fprintf(
		os.Stderr,
		"synthesized in %s (tokens in:%d out:%d total:%d)\n",
		time.Since(synthStarted).Truncate(time.Millisecond),
		synthUsage.InputTokens,
		synthUsage.OutputTokens,
		synthUsage.TotalTokens,
	)

	// Persist analysis as a JSON \"release artifact\" for later analysis.
	if analysisJSONPath == "" {
		// Prefer temp file so we can upload & delete it.
		tmp, err := os.CreateTemp("", fmt.Sprintf("gh-release-notes-%s-*.commit-artifacts.json", version))
		if err != nil {
			return fmt.Errorf("failed to create temp analysis file: %w", err)
		}
		analysisJSONPath = tmp.Name()
		analysisWasTemp = true
		_ = tmp.Close()
	}
	report := releasenotes.AnalysisReport{
		SchemaVersion:   "1.0.0",
		GeneratedAt:     time.Now().UTC(),
		RepoRoot:        repoRoot,
		ProductName:     productName,
		Version:         version,
		RevisionRange:   rangeSpec,
		TargetTag:       targetTag,
		LLMProvider:     "openai",
		LLMModel:        model,
		CommitsTotal:    len(commits),
		CommitArtifacts: artifactTraces,
		Synthesis: releasenotes.SynthesisTrace{
			DurationMs: time.Since(synthStarted).Milliseconds(),
			Usage: releasenotes.LLMUsage{
				InputTokens:  synthUsage.InputTokens,
				OutputTokens: synthUsage.OutputTokens,
				TotalTokens:  synthUsage.TotalTokens,
			},
		},
	}
	if err := releasenotes.WriteAnalysisReportJSON(analysisJSONPath, report); err != nil {
		return fmt.Errorf("failed to write analysis json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "analysis json written: %s\n", analysisJSONPath)

	if uploadAnalysisAsset {
		// Upload via gh CLI (built-in) to avoid implementing uploads.github.com multipart.
		fmt.Fprintf(os.Stderr, "uploading analysis json as release asset for %s...\n", targetTag)
		cmd := exec.CommandContext(ctx, "gh", "release", "upload", targetTag, analysisJSONPath, "--clobber")
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to upload analysis json as release asset: %w", err)
		}
		fmt.Fprintf(os.Stderr, "uploaded analysis json as release asset\n")
	}
	if analysisWasTemp {
		_ = os.Remove(analysisJSONPath)
		fmt.Fprintf(os.Stderr, "deleted temp analysis json\n")
	}

	note := releasenotes.BuildReleaseNote(
		productName,
		version,
		rangeSpec,
		commits[0].SHA,
		"openai",
		model,
		len(commits),
		len(artifacts),
		synthesis,
	)

	switch format {
	case "json":
		b, err := json.MarshalIndent(note, "", "  ")
		if err != nil {
			return fmt.Errorf("encode json: %w", err)
		}
		fmt.Println(string(b))
	case "markdown", "md", "":
		fmt.Println(releasenotes.RenderMarkdown(note))
	default:
		return fmt.Errorf("unknown --format: %s", format)
	}

	if apply {
		if targetTag == "" {
			return fmt.Errorf("--apply requires a tag (use --tag, or provide a range ending in a tag)")
		}
		existing, err := ghapi.GetReleaseByTag(ctx, targetTag)
		if err != nil {
			return fmt.Errorf("failed to look up release for tag %s: %w", targetTag, err)
		}
		if existing == nil {
			created, err := ghapi.CreateRelease(ctx, targetTag, releasenotes.RenderMarkdown(note), draft, prerelease)
			if err != nil {
				return fmt.Errorf("failed to create release for tag %s: %w", targetTag, err)
			}
			fmt.Fprintf(os.Stderr, "created GitHub Release id=%d tag=%s\n", created.ID, created.TagName)
		} else {
			updated, err := ghapi.UpdateRelease(ctx, existing.ID, releasenotes.RenderMarkdown(note))
			if err != nil {
				return fmt.Errorf("failed to update release for tag %s: %w", targetTag, err)
			}
			fmt.Fprintf(os.Stderr, "updated GitHub Release id=%d tag=%s\n", updated.ID, updated.TagName)
		}
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func printUsage() {
	fmt.Print(`gh release-notes

Usage:
  gh release-notes [--tag <tag>] [--prev-tag <tag>] [--range <a..b>] [--format <markdown|json>] [--model <model>] [--openai-key-env <ENV>] [--analysis-json <path>] [--upload-analysis-asset] [--apply] [--draft] [--prerelease]

Flags:
  --tag <tag>        Generate notes for a specific tag (default: latest tag)
  --prev-tag <tag>   Override previous tag used for range computation
  --range <a..b>     Explicit revision range (overrides tag logic)
  --format <fmt>     Output format: markdown, json (default: markdown)
  --model <model>    OpenAI model (default: gpt-5.1-2025-11-13)
  --openai-key-env   Env var to read OpenAI key from (default: OPENAI_API_KEY)
  --analysis-json    Write per-commit analysis JSON (default: temp file; deleted if temp)
  --upload-analysis-asset  Upload analysis JSON as a GitHub Release asset (requires --apply)
  --apply            Create/update GitHub Release body for the tag
  --draft            Create as draft when creating a new release
  --prerelease       Create as prerelease when creating a new release
`)
}
