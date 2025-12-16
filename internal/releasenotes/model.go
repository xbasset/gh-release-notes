package releasenotes

import "time"

type Deprecation struct {
	What       string   `json:"what"`
	Reason     string   `json:"reason"`
	Migration  string   `json:"migration"`
	CommitRefs []string `json:"commit_refs"`
}

type TLDRBullet struct {
	What   string `json:"what"`
	Why    string `json:"why"`
	Action string `json:"action"`
}

type BehaviorChange struct {
	Before string `json:"before"`
	After  string `json:"after"`
	Notes  string `json:"notes,omitempty"`
}

type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type ReleaseNoteSynthesis struct {
	Title           string           `json:"title"`
	Status          string           `json:"status"`
	Theme           string           `json:"theme"`
	TLDR            []TLDRBullet     `json:"tldr"`
	WhatsNew        []string         `json:"whats_new"`
	BehaviorChanges []BehaviorChange `json:"behavior_changes"`
	MigrationSteps  []string         `json:"migration_steps"`
	Snippets        []string         `json:"snippets"`
	Compatibility   []string         `json:"compatibility"`
	Rollout         []string         `json:"rollout"`
	Notes           []string         `json:"notes"`
	Deprecations    []Deprecation    `json:"deprecations"`
	Links           []Link           `json:"links"`
}

type ReleaseNoteMetadata struct {
	GeneratedAt   time.Time `json:"generated_at"`
	LLMProvider   string    `json:"llm_provider,omitempty"`
	LLMModel      string    `json:"llm_model,omitempty"`
	RevisionRange string    `json:"revision_range"`
	TipCommit     string    `json:"tip_commit"`
	CommitCount   int       `json:"commit_count"`
	AnalyzedCount int       `json:"analyzed_count"`
}

type ReleaseNoteHeader struct {
	ProductName string `json:"product_name"`
	Version     string `json:"version"`
	ReleaseDate string `json:"release_date"`
	Status      string `json:"status"`
	Title       string `json:"title"`
	Theme       string `json:"theme"`
}

type ReleaseNote struct {
	SchemaVersion   string              `json:"schema_version"`
	ArtifactType    string              `json:"artifact_type"`
	Metadata        ReleaseNoteMetadata `json:"metadata"`
	Header          ReleaseNoteHeader   `json:"header"`
	TLDR            []TLDRBullet        `json:"tldr"`
	WhatsNew        []string            `json:"whats_new"`
	BehaviorChanges []BehaviorChange    `json:"behavior_changes"`
	MigrationSteps  []string            `json:"migration_steps"`
	Snippets        []string            `json:"snippets"`
	Compatibility   []string            `json:"compatibility"`
	Rollout         []string            `json:"rollout"`
	Notes           []string            `json:"notes"`
	Deprecations    []Deprecation       `json:"deprecations"`
	Links           []Link              `json:"links"`
}
