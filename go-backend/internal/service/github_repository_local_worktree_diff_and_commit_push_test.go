package service

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseGitHubLocalRepositoryChangedFilesPreservesGitStatusAndFilePath(t *testing.T) {
	files := parseGitHubLocalRepositoryChangedFiles(" M changed.go\x00?? new file.go\x00")
	if len(files) != 2 {
		t.Fatalf("parsed %d changed files, want 2", len(files))
	}
	if files[0].Status != " M" || files[0].Path != "changed.go" {
		t.Fatalf("first changed file = %#v, want status %q and path %q", files[0], " M", "changed.go")
	}
	if files[1].Status != "??" || files[1].Path != "new file.go" {
		t.Fatalf("second changed file = %#v, want untracked path with spaces", files[1])
	}
}

func TestReadWorkingTreeChangesIncludesTrackedAndUntrackedDiffs(t *testing.T) {
	repositoryRoot := t.TempDir()
	runGitHubLocalRepositoryDiffTestCommand(t, repositoryRoot, "init")

	trackedFilePath := filepath.Join(repositoryRoot, "tracked.go")
	if err := os.WriteFile(trackedFilePath, []byte("package sample\n\nconst value = \"before\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGitHubLocalRepositoryDiffTestCommand(t, repositoryRoot, "add", "tracked.go")
	runGitHubLocalRepositoryDiffTestCommand(
		t,
		repositoryRoot,
		"-c", "user.name=GitHub test", "-c", "user.email=github-test@example.com", "commit", "-m", "initial",
	)
	if err := os.WriteFile(trackedFilePath, []byte("package sample\n\nconst value = \"after\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repositoryRoot, "new.go"), []byte("package sample\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	status := &GitHubLocalRepositoryDiffStatus{}
	if !status.readWorkingTreeChanges(context.Background(), repositoryRoot, "", "") {
		t.Fatal("readWorkingTreeChanges returned false for a valid local repository")
	}
	if len(status.ChangedFiles) != 2 {
		t.Fatalf("changed file count = %d, want 2", len(status.ChangedFiles))
	}
	if !strings.Contains(status.DiffPreview, `-const value = "before"`) ||
		!strings.Contains(status.DiffPreview, `+const value = "after"`) ||
		!strings.Contains(status.DiffPreview, "+++ b/new.go") ||
		!strings.Contains(status.DiffPreview, "+package sample") {
		t.Fatalf("diff preview does not show tracked and new file content:\n%s", status.DiffPreview)
	}
}

func TestNormalizeGitHubRepositoryNameFromRemoteURLSupportsGitHubRemoteFormats(t *testing.T) {
	tests := []struct {
		remoteURL string
		want      string
	}{
		{remoteURL: "https://github.com/Owner/Repository.git", want: "Owner/Repository"},
		{remoteURL: "https://token:secret@github.com/Owner/Repository", want: "Owner/Repository"},
		{remoteURL: "git@github.com:Owner/Repository.git", want: "Owner/Repository"},
		{remoteURL: "ssh://git@github.com/Owner/Repository.git", want: "Owner/Repository"},
		{remoteURL: "https://example.com/Owner/Repository.git", want: ""},
	}
	for _, test := range tests {
		if got := normalizeGitHubRepositoryNameFromRemoteURL(test.remoteURL); got != test.want {
			t.Errorf("normalizeGitHubRepositoryNameFromRemoteURL(%q) = %q, want %q", test.remoteURL, got, test.want)
		}
	}
}

func runGitHubLocalRepositoryDiffTestCommand(t *testing.T, repositoryRoot string, arguments ...string) {
	t.Helper()
	commandArguments := append([]string{"-C", repositoryRoot}, arguments...)
	command := exec.CommandContext(t.Context(), "git", commandArguments...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(arguments, " "), err, output)
	}
}
