package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var emDashSpellings = []string{
	"\u2014",
	"\x26mdash;",
	"\x26#8212;",
	"\x26#x2014;",
}

var filesOwnedByReleasePlease = []string{"CHANGELOG.md"}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, parent, dir, "no go.mod found above the test's working directory")
		dir = parent
	}
}

func trackedFiles(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
	}
	require.NoError(t, err, "git could not list the tracked files, so the sweep cannot be checked")

	var paths []string
	for p := range strings.SplitSeq(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	require.NotEmpty(t, paths, "git listed no tracked files")
	return paths
}

func textContent(t *testing.T, root, path string) ([]byte, bool) {
	t.Helper()
	full := filepath.Join(root, path)

	info, err := os.Lstat(full)
	if os.IsNotExist(err) {
		return nil, false
	}
	require.NoError(t, err, "could not stat the tracked file %s", path)
	if !info.Mode().IsRegular() {
		return nil, false
	}

	content, err := os.ReadFile(full) // #nosec G304 -- the paths come from git ls-files inside this repository
	require.NoError(t, err, "could not read the tracked file %s", path)
	if bytes.IndexByte(content, 0) >= 0 {
		return nil, false
	}
	return content, true
}

func TestNoEmDashInTrackedFiles(t *testing.T) {
	root := repoRoot(t)

	var offenses []string
	for _, path := range trackedFiles(t, root) {
		if slices.Contains(filesOwnedByReleasePlease, path) {
			continue
		}
		content, ok := textContent(t, root, path)
		if !ok {
			continue
		}
		for i, line := range strings.Split(string(content), "\n") {
			for _, spelling := range emDashSpellings {
				if strings.Contains(line, spelling) {
					offenses = append(offenses, fmt.Sprintf("%s:%d", path, i+1))
					break
				}
			}
		}
	}

	require.Empty(t, offenses, "em dash found in %d place(s); use a comma, a colon, a period or parentheses, or write it as an escape where code must match it:\n%s",
		len(offenses), strings.Join(offenses, "\n"))
}
