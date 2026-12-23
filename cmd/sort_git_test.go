package cmd

import (
	"io"
	"os"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureOutput runs f and returns what it wrote to stdout and stderr.
func captureOutput(t *testing.T, f func()) (string, string) {
	t.Helper()
	outR, outW, err := os.Pipe()
	require.NoError(t, err)
	errR, errW, err := os.Pipe()
	require.NoError(t, err)

	oldStdout, oldStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	defer func() { os.Stdout, os.Stderr = oldStdout, oldStderr }()

	f()

	outW.Close()
	errW.Close()
	stdout, err := io.ReadAll(outR)
	require.NoError(t, err)
	stderr, err := io.ReadAll(errR)
	require.NoError(t, err)
	return string(stdout), string(stderr)
}

// chdirRepoWithTags creates a repository on disk with one commit carrying the
// given tags, and makes it the working directory for the test.
func chdirRepoWithTags(t *testing.T, tags ...string) {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	require.NoError(t, err)
	worktree, err := repo.Worktree()
	require.NoError(t, err)
	hash, err := worktree.Commit("Initial commit", &git.CommitOptions{
		AllowEmptyCommits: true,
		Author:            &object.Signature{Name: "Test", Email: "test@example.com"},
	})
	require.NoError(t, err)
	for _, tag := range tags {
		_, err := repo.CreateTag(tag, hash, nil)
		require.NoError(t, err)
	}

	oldDir, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
}

func TestSortGitWarnsAboutInvalidTagsOnStderr(t *testing.T) {
	chdirRepoWithTags(t, "1.10.0", "1.9.0", "not-a-version")
	gitTags = true
	defer func() { gitTags = false }()

	var err error
	stdout, stderr := captureOutput(t, func() {
		err = RunSort(&cobra.Command{}, nil)
	})

	assert.NoError(t, err)
	assert.Equal(t, "1.9.0 1.10.0\n", stdout)
	assert.Contains(t, stderr, "Could not parse tag not-a-version as semver")
}
