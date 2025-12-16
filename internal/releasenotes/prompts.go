package releasenotes

import "strings"

const ReleaseNoteSystemPrompt = `You are an expert technical writer creating release notes for software users.

Your task is to produce a \"great release note\" that is a mini product artifact:
- Scannable in 30 seconds
- Clear about impact and any required action
- Safe to upgrade with (behavior changes, migration notes, sharp edges)
- Includes copy/paste snippets when relevant

Guidelines:
- Write for END USERS (and admins) — avoid implementation details.
- Put the \"do I need to care?\" answer first via TL;DR (What/Why/Action).
- Be explicit about breaking changes and migration steps.
- If something is unknown, omit it or leave the relevant list empty — do not invent facts.
- Prefer concrete, actionable wording over vague statements.
- Use active voice and present tense.

Output format: Respond with valid JSON matching the provided schema.`

func BuildReleaseNoteSynthesisPrompt(productName, version, artifactsSummary string) string {
	parts := []string{
		"Synthesize the following commit analyses into a GREAT release note that matches the template below.",
		"",
		"## Product: " + productName,
		"## Version: " + version,
		"",
		"## Commit Analyses",
		"",
		artifactsSummary,
		"",
		"## Output Template (must match schema fields)",
		"",
		"Title: Actionable change in plain language (include default-on/beta if relevant)",
		"Status: GA/Beta/Preview",
		"Theme: 1 sentence capturing the release essence",
		"TL;DR: 2–3 bullets, each containing:",
		"  - What: what changed",
		"  - Why: why it matters",
		"  - Action: \"Action required: Yes/No. If yes: ...\"",
		"",
		"What's new: bullet list of user-facing additions/changes",
		"Behavior changes: before/after pairs; include gotchas/limits in notes if needed",
		"Migration / How to use: numbered steps (only if action is required or usage changed)",
		"Copy/paste snippets: include short code/curl/config examples when they reduce ambiguity",
		"Compatibility: bullet list (versions affected, requirements, not supported)",
		"Rollout: bullet list (availability, default behavior, deprecation timelines)",
		"Notes: bullet list of limits, known issues, pricing/quotas, hazards",
		"Deprecations: include ALL breaking/deprecation items with migration guidance",
		"Links: label+url list (docs, migration guide, changelog) only when clearly implied",
		"",
		"## Strict instructions",
		"- Do NOT invent links, rollout regions, timelines, or metrics unless explicitly supported by the analyses.",
		"- Keep each field concise; prefer fewer high-signal bullets over many low-signal ones.",
		"- Ensure TL;DR answers action required unambiguously.",
		"",
		"Remember: Write for end users, not developers!",
	}
	return strings.Join(parts, "\n")
}
