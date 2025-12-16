package releasenotes

import "time"

func BuildReleaseNote(productName, version, revisionRange, tipCommit, llmProvider, llmModel string, commitCount, analyzedCount int, synthesis ReleaseNoteSynthesis) ReleaseNote {
	now := time.Now().UTC()
	meta := ReleaseNoteMetadata{
		GeneratedAt:   now,
		LLMProvider:   llmProvider,
		LLMModel:      llmModel,
		RevisionRange: revisionRange,
		TipCommit:     tipCommit,
		CommitCount:   commitCount,
		AnalyzedCount: analyzedCount,
	}
	head := ReleaseNoteHeader{
		ProductName: productName,
		Version:     version,
		ReleaseDate: now.Format("2006-01-02"),
		Status:      synthesis.Status,
		Title:       synthesis.Title,
		Theme:       synthesis.Theme,
	}
	return ReleaseNote{
		SchemaVersion:   "1.1.0",
		ArtifactType:    "release-note",
		Metadata:        meta,
		Header:          head,
		TLDR:            synthesis.TLDR,
		WhatsNew:        synthesis.WhatsNew,
		BehaviorChanges: synthesis.BehaviorChanges,
		MigrationSteps:  synthesis.MigrationSteps,
		Snippets:        synthesis.Snippets,
		Compatibility:   synthesis.Compatibility,
		Rollout:         synthesis.Rollout,
		Notes:           synthesis.Notes,
		Deprecations:    synthesis.Deprecations,
		Links:           synthesis.Links,
	}
}
