package sourcepackages

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedInstallKeepsLockedRepositoryAndDefaultRange(t *testing.T) {
	workspace := graphWorkspace(t)
	repository := makeGraphRepository(t, workspace, "source repo", nil)
	if err := os.WriteFile(filepath.Join(repository, "library.pome"), []byte("library entry"), 0644); err != nil {
		t.Fatal(err)
	}
	publishGraphRelease(t, repository, "v1.2.0", "v1.2.0")
	project := makeGraphProject(t, workspace, "app")
	registry := filepath.Join(workspace, "registries", "pomec.registry.json")
	if err := os.Mkdir(filepath.Dir(registry), 0755); err != nil {
		t.Fatal(err)
	}
	writeRegistry := func(data string) {
		t.Helper()
		if err := os.WriteFile(registry, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeRegistry(`{"version":1,"packages":{"mathkit":{"repository":"../source repo","entry":"library.pome"},"checked":{"repository":"../source repo"}}}`)
	ctx := context.Background()
	manage := func(action string, args ...string) error {
		t.Helper()
		return Manage(ctx, Options{Project: project, Action: action, Registry: "../registries/pomec.registry.json", Arguments: args}, io.Discard)
	}
	if err := manage("install", "mathkit", "missing"); err == nil || !strings.Contains(err.Error(), "not in the configured registry") {
		t.Fatalf("unknown package: %v", err)
	}
	if _, err := os.Stat(LockPath(project)); !os.IsNotExist(err) {
		t.Fatal("an unresolvable request published part of the lock")
	}
	if err := manage("install", "mathkit", "checked@1.2.0"); err != nil {
		t.Fatal(err)
	}
	locked := func() lockFile {
		t.Helper()
		lock, err := readLock(filepath.Dir(project))
		if err != nil {
			t.Fatal(err)
		}
		return lock
	}
	first := locked().Packages["mathkit"]
	if first.Requirement != "^1.2.0" || first.Repository != "../source repo" || first.Version != "1.2.0" || first.Entry != "library.pome" {
		t.Fatalf("unexpected registry lock: %+v", first)
	}
	if checked := locked().Packages["checked"]; checked.Requirement != "1.2.0" || checked.Entry != "index.pome" {
		t.Fatalf("explicit version or default entry lost: %+v", checked)
	}
	publishGraphRelease(t, repository, "v1.3.0", "v1.3.0")
	publishGraphRelease(t, repository, "v2.0.0", "v2.0.0")
	writeRegistry(`{"version":1,"packages":{"mathkit":{"repository":"../other repo"}}}`)
	if err := manage("install", "mathkit"); err != nil {
		t.Fatal(err)
	}
	if locked().Packages["mathkit"].Commit != first.Commit {
		t.Fatal("name-only reinstall changed the locked revision")
	}
	if err := manage("update", "mathkit"); err != nil {
		t.Fatal(err)
	}
	updated := locked().Packages["mathkit"]
	if updated.Version != "1.3.0" || updated.Repository != first.Repository || updated.Entry != first.Entry {
		t.Fatalf("update did not retain the selected repository and range: %+v", updated)
	}
	if err := manage("install", "mathkit@2.0.0"); err != nil {
		t.Fatal(err)
	}
	if latest := locked().Packages["mathkit"]; latest.Version != "2.0.0" || latest.Requirement != "2.0.0" || latest.Repository != first.Repository {
		t.Fatalf("explicit install did not replace the version requirement: %+v", latest)
	}
}

type registryTransport func(*http.Request) (*http.Response, error)

func (t registryTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return t(request)
}

func TestRemoteRegistryRequiresHTTPSThroughRedirectAndLookup(t *testing.T) {
	ctx := context.Background()
	client := &http.Client{CheckRedirect: checkRegistryRedirect,
		Transport: registryTransport(func(request *http.Request) (*http.Response, error) {
			if request.URL.Scheme != "https" {
				t.Fatalf("issued a request to an insecure endpoint: %s", request.URL)
			}
			if request.URL.Path == "/redirect" {
				return &http.Response{StatusCode: http.StatusFound, Body: http.NoBody,
					Header: http.Header{"Location": {"http://registry.example.org/index"}}}, nil
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(
				`{"version":1,"packages":{"remote":{"repository":"https://git.example.org/math.git"},"local":{"repository":"../private"}}}`))}, nil
		})}
	registry, err := readRemoteRegistry(ctx, client, "https://registry.example.org/index")
	if err != nil {
		t.Fatal(err)
	}
	repo, entry, err := registry.lookup(t.TempDir(), "remote")
	if err != nil || repo != "https://git.example.org/math.git" || entry != "index.pome" {
		t.Fatalf("HTTPS registry lookup: %q %q %v", repo, entry, err)
	}
	if _, _, err = registry.lookup(t.TempDir(), "local"); err == nil {
		t.Fatal("an HTTPS registry selected a local repository")
	}
	if _, err = readRemoteRegistry(ctx, client, "https://registry.example.org/redirect"); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("expected downgrade rejection, got %v", err)
	}
}

func TestRegistryRejectsAmbiguousConfiguration(t *testing.T) {
	for _, document := range []string{
		`{"version":1,"version":1,"packages":{}}`,
		`{"version":1,"packages":null}`,
		`{"version":1,"packages":{"kit":{"repository":"../a"},"kit":{"repository":"../b"}}}`,
		`{"version":1,"packages":{"kit":{"repository":"../a","repository":"../b"}}}`,
		`{"version":1,"packages":{"kit":{"repository":"../a","entry":"../index.pome"}}}`,
		`{"version":1,"packages":{"kit":{"repository":"../a","unknown":true}}}`,
	} {
		if _, err := parseRegistry([]byte(document)); err == nil {
			t.Errorf("accepted an invalid source registry: %s", document)
		}
	}
}
