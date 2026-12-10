package sourcepackages

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSourcePackageLifecycle(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("source package filesystem lock is available on Linux")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is required")
	}
	ctx := context.Background()
	workspace := t.TempDir()
	t.Setenv("GIT_DIR", filepath.Join(workspace, "unrelated-repository"))
	repository := filepath.Join(workspace, "package repository")
	project := filepath.Join(workspace, "pomec.json")
	if err := os.WriteFile(project, []byte(`{"version":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) {
		t.Helper()
		if _, err := gitOutput(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	runGit("init", "--quiet", repository)
	commit := func(tag, content string) {
		t.Helper()
		entry := filepath.Join(repository, "index.pome")
		if err := os.WriteFile(entry, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		runGit("-C", repository, "add", "--", "index.pome")
		runGit("-C", repository, "-c", "user.name=Package Test", "-c", "user.email=packages@example.invalid", "commit", "--quiet", "-m", tag)
		runGit("-C", repository, "-c", "user.name=Package Test", "-c", "user.email=packages@example.invalid", "tag", "-a", tag, "-m", tag)
	}
	manage := func(action string, args ...string) {
		t.Helper()
		if err := Manage(ctx, Options{Project: project, Action: action, Entry: "index.pome", Arguments: args}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	source := func(expected string) string {
		t.Helper()
		loc, release, err := Open(ctx, project)
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		if len(loc) != 1 || loc[0].Name != "mathkit" {
			t.Fatal("wrong source packages", loc)
		}
		b, err := os.ReadFile(loc[0].Entry)
		if err != nil || string(b) != expected {
			t.Fatalf("source = %q, want %q, error %v", b, expected, err)
		}
		return loc[0].Root
	}
	commit("v1.2.0", "v1.2.0")
	manage("install", "mathkit", "./package repository", "^1.2.0")
	first := source("v1.2.0")
	commit("v1.3.0", "v1.3.0")
	commit("v2.0.0", "v2.0.0")
	if err := os.WriteFile(filepath.Join(first, "index.pome"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Open(ctx, project); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("invalid cache accepted: %v", err)
	}
	manage("install")
	source("v1.2.0")
	manage("update", "mathkit")
	second := source("v1.3.0")
	if first == second {
		t.Fatal("update did not publish a different snapshot")
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatal("update retained the inactive snapshot")
	}
	_, release, err := Open(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	limited, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	err = Manage(limited, Options{Project: project, Action: "uninstall", Arguments: []string{"mathkit"}}, io.Discard)
	cancel()
	release()
	if err == nil || err != context.DeadlineExceeded {
		t.Fatalf("uninstall did not wait for the source reader: %v", err)
	}
	source("v1.3.0")
	manage("uninstall", "mathkit")
	if _, err = os.Stat(second); !os.IsNotExist(err) {
		t.Fatal("uninstall retained the inactive snapshot")
	}
	manage("install")
	loc, release, err := Open(ctx, project)
	if err != nil || len(loc) != 0 {
		t.Fatal("uninstalled package was restored", loc, err)
	}
	release()
}
