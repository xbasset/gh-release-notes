package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type Tag struct {
	Name string
	SHA  string
	Date time.Time
}

type Commit struct {
	SHA         string
	ShortSHA    string
	Subject     string
	Body        string
	Author      string
	AuthorEmail string
	AuthorDate  time.Time
}

type DiffStat struct {
	FilesChanged int
	Insertions   int
	Deletions    int
}

func runGit(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
	}
	return stdout.String(), nil
}

func RepositoryRoot(ctx context.Context) (string, error) {
	out, err := runGit(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func ResolveRevision(ctx context.Context, rev string) (string, error) {
	out, err := runGit(ctx, "rev-parse", "--verify", rev)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func RootCommit(ctx context.Context) (string, error) {
	out, err := runGit(ctx, "rev-list", "--max-parents=0", "HEAD")
	if err != nil {
		return "", err
	}
	lines := strings.Fields(out)
	if len(lines) == 0 {
		return "", errors.New("unable to determine root commit")
	}
	return lines[0], nil
}

func ListTagsByDate(ctx context.Context) ([]Tag, error) {
	// name\ttaggerdate\tcreatordate\tobjectname
	out, err := runGit(ctx,
		"for-each-ref",
		"--format=%(refname:strip=2)\t%(taggerdate:iso8601)\t%(creatordate:iso8601)\t%(objectname)",
		"refs/tags",
	)
	if err != nil {
		return nil, err
	}

	var tags []Tag
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		name := parts[0]
		tagger := ""
		creator := ""
		if len(parts) > 1 {
			tagger = parts[1]
		}
		if len(parts) > 2 {
			creator = parts[2]
		}
		dateStr := tagger
		if dateStr == "" {
			dateStr = creator
		}
		if dateStr == "" {
			continue
		}
		// Go parses RFC3339 with timezone; iso8601 from git should be compatible.
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(dateStr))
		if err != nil {
			// Git sometimes emits "YYYY-MM-DD HH:MM:SS +ZZZZ".
			t, err = time.Parse("2006-01-02 15:04:05 -0700", strings.TrimSpace(dateStr))
			if err != nil {
				continue
			}
		}
		sha, err := ResolveRevision(ctx, name)
		if err != nil {
			continue
		}
		tags = append(tags, Tag{Name: name, SHA: sha, Date: t})
	}

	sort.Slice(tags, func(i, j int) bool { return tags[i].Date.Before(tags[j].Date) })
	return tags, nil
}

func FindTag(tags []Tag, name string) (Tag, bool) {
	for _, t := range tags {
		if t.Name == name {
			return t, true
		}
	}
	return Tag{}, false
}

func PreviousTag(tags []Tag, target string) (Tag, bool) {
	for i, t := range tags {
		if t.Name == target {
			if i-1 >= 0 {
				return tags[i-1], true
			}
			return Tag{}, false
		}
	}
	return Tag{}, false
}

func ListCommitsInRange(ctx context.Context, rangeSpec string) ([]Commit, error) {
	// Use a single git log call and parse with NUL separators.
	// Fields: SHA\x00short\x00author\x00email\x00date\x00subject\x00body\x00\n
	format := "%H%x00%h%x00%an%x00%ae%x00%aI%x00%s%x00%b%x00"
	args := []string{"log", "--reverse", "--format=" + format, rangeSpec}
	out, err := runGit(ctx, args...)
	if err != nil {
		return nil, err
	}

	var commits []Commit
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) < 7 {
			continue
		}
		date, err := time.Parse(time.RFC3339, strings.TrimSpace(parts[4]))
		if err != nil {
			continue
		}
		commits = append(commits, Commit{
			SHA:         parts[0],
			ShortSHA:    parts[1],
			Author:      parts[2],
			AuthorEmail: parts[3],
			AuthorDate:  date,
			Subject:     strings.TrimSpace(parts[5]),
			Body:        strings.TrimSpace(parts[6]),
		})
	}

	// Return newest->oldest (Python uses newest first); we logged reverse for stable parsing.
	for i, j := 0, len(commits)-1; i < j; i, j = i+1, j-1 {
		commits[i], commits[j] = commits[j], commits[i]
	}
	return commits, nil
}

func DiffStatForCommit(ctx context.Context, sha string) (DiffStat, error) {
	out, err := runGit(ctx, "show", "--numstat", "--format=", sha)
	if err != nil {
		return DiffStat{}, err
	}
	files := 0
	ins := 0
	del := 0
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		files++
		if parts[0] != "-" {
			if n, err := atoi(parts[0]); err == nil {
				ins += n
			}
		}
		if parts[1] != "-" {
			if n, err := atoi(parts[1]); err == nil {
				del += n
			}
		}
	}
	return DiffStat{FilesChanged: files, Insertions: ins, Deletions: del}, nil
}

func atoi(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty")
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not int: %q", s)
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}
