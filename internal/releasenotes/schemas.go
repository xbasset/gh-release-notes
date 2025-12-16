package releasenotes

// This file defines JSON Schemas for OpenAI structured outputs.

func CommitArtifactSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"category": map[string]any{
				"type":        "string",
				"enum":        []any{"feature", "fix", "security", "performance", "refactor", "chore", "other"},
				"description": "High-level change category.",
			},
			"is_breaking": map[string]any{
				"type":        "boolean",
				"description": "True if this commit introduces a breaking change.",
			},
			"intent_summary": map[string]any{
				"type":        "string",
				"description": "One sentence, user-friendly summary of what changed.",
			},
			"behavior_before": map[string]any{
				"type":        "string",
				"description": "Optional: what users experienced before.",
			},
			"behavior_after": map[string]any{
				"type":        "string",
				"description": "Optional: what users experience after.",
			},
			"technical_highlights": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Up to 5 short technical highlights.",
			},
		},
		"required": []any{"category", "is_breaking", "intent_summary", "behavior_before", "behavior_after", "technical_highlights"},
	}
}

func ReleaseNoteSynthesisSchema() map[string]any {
	deprecation := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"what":        map[string]any{"type": "string"},
			"reason":      map[string]any{"type": "string"},
			"migration":   map[string]any{"type": "string"},
			"commit_refs": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"required": []any{"what", "reason", "migration", "commit_refs"},
	}

	tldrBullet := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"what":   map[string]any{"type": "string", "description": "What changed (plain language)."},
			"why":    map[string]any{"type": "string", "description": "Why it matters to users."},
			"action": map[string]any{"type": "string", "description": "Action required: Yes/No. If yes: what to do."},
		},
		"required": []any{"what", "why", "action"},
	}

	behaviorChange := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"before": map[string]any{"type": "string"},
			"after":  map[string]any{"type": "string"},
			"notes":  map[string]any{"type": "string"},
		},
		"required": []any{"before", "after", "notes"},
	}

	link := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"label": map[string]any{"type": "string"},
			"url":   map[string]any{"type": "string"},
		},
		"required": []any{"label", "url"},
	}

	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"title":            map[string]any{"type": "string", "description": "Actionable title in plain language."},
			"status":           map[string]any{"type": "string", "description": "GA/Beta/Preview (or similar)."},
			"theme":            map[string]any{"type": "string", "description": "One sentence theme capturing release essence."},
			"tldr":             map[string]any{"type": "array", "items": tldrBullet, "minItems": 2, "maxItems": 3},
			"whats_new":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"behavior_changes": map[string]any{"type": "array", "items": behaviorChange},
			"migration_steps":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"snippets":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"compatibility":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"rollout":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"notes":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"deprecations":     map[string]any{"type": "array", "items": deprecation},
			"links":            map[string]any{"type": "array", "items": link},
		},
		"required": []any{
			"title",
			"status",
			"theme",
			"tldr",
			"whats_new",
			"behavior_changes",
			"migration_steps",
			"snippets",
			"compatibility",
			"rollout",
			"notes",
			"deprecations",
			"links",
		},
	}
}
