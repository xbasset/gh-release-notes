## gh-release-notes

A `gh` CLI extension that generates user-facing release notes from git commits using OpenAI structured outputs, and can optionally create/update the GitHub Release body.

### Quickstart

**1) List existing releases**

```bash
gh release list
```

**2) Create a new release (using GitHub CLI)**

Create a release for an existing tag (example):

```bash
TAG=v1.2.3
gh release create "$TAG" --title "$TAG" --draft
```

**3) Generate + apply release notes (using this extension)**

This will compute the tag range, call the LLM, and **update the release body** for the tag:

```bash
export OPENAI_API_KEY="..."
gh release-notes --tag "$TAG" --apply
```

If you also want to upload the per-commit analysis JSON as a **release asset** (and delete the local temp file):

```bash
gh release-notes --tag "$TAG" --apply --upload-analysis-asset
```

### Install (local dev)

```bash
gh extension install .
```

### Configure OpenAI

Set an API key in your environment:

```bash
export OPENAI_API_KEY="..."
```

You can also point the extension at a different env var name via `--openai-key-env`.

### Usage

Generate release notes for the latest tag range and print Markdown:

```bash
gh release-notes
```

Generate for a specific tag:

```bash
gh release-notes --tag v1.2.3
```

Override the previous tag used for the range:

```bash
gh release-notes --tag v1.2.3 --prev-tag v1.2.2
```

Use an explicit git range:

```bash
gh release-notes --range v1.2.2..v1.2.3
```

Emit the structured release-note JSON:

```bash
gh release-notes --format json
```

Write the per-commit analysis “artifact” JSON (for later analysis):

```bash
gh release-notes --analysis-json /tmp/release-notes.commit-artifacts.json
```

If you don’t specify `--analysis-json`, the extension writes it to a **temp file** and (by default) deletes it at the end of the run.

Update (or create) the GitHub Release body for the tag:

```bash
gh release-notes --apply
```

When creating a new release, you can set:

```bash
gh release-notes --apply --draft
# or
gh release-notes --apply --prerelease
```

### Generate + upload analysis artifacts (CI)

The extension writes a per-commit analysis JSON file (commit artifacts + timings + token usage). You can upload it alongside your release process.

**Upload as a GitHub Release asset and delete local temp file** (recommended for your workflow):

```yaml
- name: Generate release notes + upload analysis asset
  run: gh release-notes --apply --upload-analysis-asset
  env:
    OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
    GH_TOKEN: ${{ github.token }}
```

**Upload as a GitHub Actions workflow artifact** (alternative for internal analysis):

```yaml
- name: Generate release notes + analysis
  run: gh release-notes --apply --analysis-json release-notes/commit-artifacts.json
  env:
    OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}

- name: Upload analysis artifact
  uses: actions/upload-artifact@v4
  with:
    name: release-notes-commit-artifacts
    path: release-notes/commit-artifacts.json
```

### GitHub Actions secrets

If you run this extension inside GitHub Actions, add a repository/org secret named `OPENAI_API_KEY` and pass it as an env var:

```yaml
- name: Generate release notes
  run: gh release-notes --apply
  env:
    OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
```

Notes:
- The extension uses the authenticated `gh` context for GitHub API calls.
- Structured output support depends on the chosen OpenAI model; use `--model` to override if needed.

### Example GitHub Actions workflow (create release + update notes)

This workflow runs on tag pushes (e.g. `v1.2.3`), creates a draft release via `gh`, then generates and applies release notes using this extension. It also uploads the analysis JSON as a release asset.

```yaml
name: release-notes

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version-file: gh-release-notes/go.mod

      - name: Build + install extension
        working-directory: gh-release-notes
        run: |
          go build
          gh extension remove release-notes || true
          gh extension install . --force
        env:
          GH_TOKEN: ${{ github.token }}

      - name: Create release (draft)
        run: |
          TAG="${GITHUB_REF_NAME}"
          gh release create "$TAG" --title "$TAG" --draft || true
        env:
          GH_TOKEN: ${{ github.token }}

      - name: Generate + apply release notes (and upload analysis asset)
        run: |
          TAG="${GITHUB_REF_NAME}"
          gh release-notes --tag "$TAG" --apply --upload-analysis-asset
        env:
          GH_TOKEN: ${{ github.token }}
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
```
