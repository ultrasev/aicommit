// Package gitrepo wraps read-only and commit git operations.
package gitrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrNoStagedChanges is returned when the index has no staged diff.
var ErrNoStagedChanges = errors.New("no staged changes")

// Repo runs git commands in a specific working directory.
type Repo struct {
	dir string
}

// New creates a Repo rooted at dir. If dir is empty, the current directory is used.
func New(dir string) *Repo {
	return &Repo{dir: dir}
}

func (r *Repo) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if r.dir != "" {
		cmd.Dir = r.dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
		}
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

// StagedDiff returns the diff between HEAD and the index.
func (r *Repo) StagedDiff(ctx context.Context) (string, error) {
	out, err := r.run(ctx, "diff", "--cached", "--no-ext-diff", "--no-color")
	if err != nil {
		return "", err
	}
	diff := string(out)
	if strings.TrimSpace(diff) == "" {
		return "", ErrNoStagedChanges
	}
	return diff, nil
}

// Commit commits staged changes using git's message argument directly (no shell).
func (r *Repo) Commit(ctx context.Context, message string) error {
	_, err := r.run(ctx, "commit", "-m", message)
	return err
}
