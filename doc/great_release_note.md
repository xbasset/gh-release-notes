A “great release note” is a mini product artifact: it reduces user uncertainty, speeds adoption, prevents breakage, and is scannable in 30 seconds.

What “great” looks like

1) Lead with the user impact (not the feature)
	•	Say what changed in terms of outcomes: faster, cheaper, simpler, safer, more reliable.
	•	Name who it’s for: “If you use X…”, “For platform admins…”, “For SDK users…”

2) Put the “do I need to care?” answer in the first 2 lines
	•	Is it breaking?
	•	Is action required?
	•	Is it opt-in / default-on?
	•	Is it GA / beta / preview?

3) Give the minimum viable details to upgrade confidently
	•	What’s new
	•	What’s different (behavior changes)
	•	What to do now (steps)
	•	What to watch for (gotchas / limits)

4) Include copy-pasteable snippets
	•	Before/after code
	•	Curl examples
	•	Config diffs
	•	Exact error strings if relevant
This is the difference between “read” and “adopted.”

5) Be explicit about compatibility and rollout
	•	Versions affected
	•	SDK/API versions
	•	Deprecation timelines
	•	Gradual rollout notes (“rolling out over 7 days”, “available in us-east-1 first”)

6) Don’t hide the sharp edges
	•	Known limitations
	•	Rate limits / quotas / pricing implications
	•	Migration hazards
	•	Backwards-compat behavior

7) Link to deeper docs, but keep the note complete
A great release note should stand alone for 80% of readers, with links for the other 20%.

⸻

A high-signal release note template

Title: Actionable change in plain language
Date: YYYY-MM-DD • Status: GA/Beta/Preview
TL;DR (2–3 bullets):
	•	What: …
	•	Why it matters: …
	•	Do you need to do anything? Yes/No. If yes: …

What’s new
	•	…

Behavior changes
	•	Before: …
	•	After: …

Migration / How to use
	1.	…
	2.	…

# copy/paste example

Compatibility
	•	Affects: …
	•	Requires: …
	•	Not supported: …

Rollout
	•	Available in: …
	•	Default behavior: …
	•	Deprecation: …

Notes
	•	Limits: …
	•	Known issues: …

Links
	•	Docs: …
	•	Migration guide: …
	•	Changelog / SDK release: …

⸻

Example (concise but excellent)

Improved retry behavior for POST /v1/payments (default-on)
2025-12-16 • GA

TL;DR
	•	What: We now retry certain transient upstream failures automatically.
	•	Why it matters: Fewer failed requests during brief network/service blips.
	•	Action required: No, unless you implemented custom retries—see “Behavior changes.”

Behavior changes
	•	Previously, some 5xx errors returned immediately.
	•	Now, we may retry up to 2 times with jittered backoff (max ~1.5s added latency).

If you have custom retries
	•	Avoid double-retrying by excluding: 502, 503, 504 when Idempotency-Key is present.

curl -X POST ... \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '...'

Compatibility
	•	Works with all API versions; no SDK update required.

Limits / notes
	•	Retries apply only to requests with a valid Idempotency-Key.
	•	Retries do not occur on validation errors (4xx).

