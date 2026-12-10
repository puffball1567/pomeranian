package sourcepackagecli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchCommandReadsCatalogWithoutCreatingPackageState(t *testing.T) {
	directory := t.TempDir()
	project := filepath.Join(directory, "pomec.json")
	catalog := filepath.Join(directory, "index.json")
	if err := os.WriteFile(project, []byte(`{"version":1,"sourceRegistry":"index.json"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catalog, []byte(`{"version":1,"packages":{
		"mathkit":{"repository":"../mathkit","description":"Numeric toolkit"},
		"math-extras":{"repository":"../math-extras","description":"Extra operations"},
		"vector":{"repository":"../vector","keywords":["mathkit"]}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"mathkit"}, "Pomeranian (showing 2 of 2)\n  mathkit\t../mathkit\tNumeric toolkit\n  vector\t../vector\n"},
		{[]string{"-limit", "1", "mathkit"}, "Pomeranian (showing 1 of 2)\n  mathkit\t../mathkit\tNumeric toolkit\n"},
		{[]string{"-limit", "0"}, "Pomeranian (showing 3 of 3)\n  math-extras\t../math-extras\tExtra operations\n  mathkit\t../mathkit\tNumeric toolkit\n  vector\t../vector\n"},
		{[]string{"no-match"}, "Pomeranian (showing 0 of 0)\n"},
	} {
		var out, diag bytes.Buffer
		args := append([]string{"-source", "pomeranian", "-project", project}, tc.args...)
		client := &http.Client{Transport: searchTransport(func(request *http.Request) (*http.Response, error) {
			t.Errorf("catalog-only search contacted %s", request.URL.Host)
			return nil, fmt.Errorf("unexpected outbound request")
		})}
		if err := runSearch(context.Background(), args, &out, &diag, client); err != nil ||
			out.String() != tc.want || diag.Len() != 0 {
			t.Fatalf("search %v got %q, diagnostic %q, error %v", args, out.String(), diag.String(), err)
		}
	}
	for _, name := range []string{".pomec", "pomec.lock.json"} {
		if _, err := os.Lstat(filepath.Join(directory, name)); !os.IsNotExist(err) {
			t.Fatal("search created package state", name)
		}
	}
	var out, diag bytes.Buffer
	if err := Run(context.Background(), "search", []string{"-limit", "-1"}, &out, &diag); err == nil ||
		!strings.Contains(err.Error(), "nonnegative") {
		t.Fatalf("unexpected limit diagnostic: %v", err)
	}
}

type searchTransport func(*http.Request) (*http.Response, error)

func (transport searchTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return transport(r)
}

func TestSearchCombinesRegistriesAndForges(t *testing.T) {
	directory := t.TempDir()
	project := filepath.Join(directory, "pomec.json")
	if err := os.WriteFile(project, []byte(`{"version":1,"sourceRegistry":"index.json"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "index.json"), []byte(`{"version":1,"packages":{
		"sqlite3":{"repository":"https://example.org/sqlite3.git"}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: searchTransport(func(request *http.Request) (*http.Response, error) {
		query := request.URL.Query()
		var payload string
		response := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header)}
		switch request.URL.Host + request.URL.Path {
		case "raw.githubusercontent.com/microsoft/vcpkg/master/versions/baseline.json":
			payload = `{"default":{"sqlite3":{"baseline":"3.54.0","port-version":2},"sqlite-orm":{"baseline":"1.9"},"curl":{"baseline":"8.0"}}}`
		case "center2.conan.io/v2/conans/search":
			if query.Get("q") != "*sqlite*" {
				t.Errorf("unexpected Conan search: %s", query)
			}
			payload = `{"results":["sqlite3/3.1@_/_","sqlite3/3.2@_/_","sqlitecpp/1.0@_/_"]}`
		case "api.github.com/search/repositories":
			if query.Get("q") != "sqlite is:public" {
				t.Errorf("unexpected GitHub search: %s", query)
			}
			payload = `{"total_count":101,"items":[{"full_name":"sqlite/sqlite","description":"SQLite\nsource\u001b[2J","html_url":"https://github.com/sqlite/sqlite"}]}`
		case "gitlab.com/api/v4/projects":
			if query.Get("search") != "sqlite" || query.Get("visibility") != "public" {
				t.Errorf("unexpected GitLab search: %s", query)
			}
			response.Header.Set("X-Total", "51")
			payload = `[{"path_with_namespace":"project/sqlite","web_url":"https://gitlab.com/project/sqlite","description":null}]`
		default:
			return nil, fmt.Errorf("unexpected search URL: %s", request.URL)
		}
		response.Body = io.NopCloser(strings.NewReader(payload))
		return response, nil
	})}
	var out, diag bytes.Buffer
	err := runSearch(context.Background(), []string{"-project", project, "-limit", "1", "sqlite"}, &out, &diag, client)
	want := "Pomeranian (showing 1 of 1)\n  sqlite3\thttps://example.org/sqlite3.git\n" +
		"vcpkg (showing 1 of 2)\n  vcpkg:sqlite3\thttps://vcpkg.io/en/package/sqlite3.html\t3.54.0#2\n" +
		"Conan Center (showing 1 of 2)\n  sqlite3\thttps://conan.io/center/recipes/sqlite3\n" +
		"GitHub (showing 1 of 101)\n  sqlite/sqlite\thttps://github.com/sqlite/sqlite\tSQLite source [2J\n" +
		"GitLab.com (showing 1 of 51)\n  project/sqlite\thttps://gitlab.com/project/sqlite\n"
	if err != nil || out.String() != want || diag.Len() != 0 {
		t.Fatalf("search got %q, diagnostic %q, error %v", out.String(), diag.String(), err)
	}
}

func TestSearchRetainsResultsDuringProviderFailure(t *testing.T) {
	project := filepath.Join(t.TempDir(), "pomec.json")
	if err := os.WriteFile(project, []byte(`{"version":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: searchTransport(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "raw.githubusercontent.com" {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"default":{}}`))}, nil
		}
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
	})}
	var out, diag bytes.Buffer
	if err := runSearch(context.Background(), []string{"-project", project, "sqlite"}, &out, &diag, client); err != nil ||
		out.String() != "vcpkg (showing 0 of 0)\n" || !strings.Contains(diag.String(), "GitHub search: HTTP 429") {
		t.Fatalf("partial search got %q, diagnostic %q, error %v", out.String(), diag.String(), err)
	}
	if err := runSearch(context.Background(), []string{"-source", "github", "sqlite"}, &out, &diag, client); err == nil ||
		!strings.Contains(err.Error(), "GitHub search: HTTP 429") {
		t.Fatalf("single unavailable source returned %v", err)
	}
}

func TestSearchDistinguishesNoMatchesFromTotalProviderFailure(t *testing.T) {
	project := filepath.Join(t.TempDir(), "pomec.json")
	if err := os.WriteFile(project, []byte(`{"version":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	args := []string{"-project", project, "no-matching-library"}
	t.Run("no matches", func(t *testing.T) {
		payloads := map[string]string{
			"raw.githubusercontent.com": `{"default":{"sqlite3":{"baseline":"3.54.1"}}}`,
			"center2.conan.io":          `{"results":[]}`,
			"api.github.com":            `{"total_count":0,"incomplete_results":false,"items":[]}`,
			"gitlab.com":                `[]`,
		}
		client := &http.Client{Transport: searchTransport(func(request *http.Request) (*http.Response, error) {
			payload, ok := payloads[request.URL.Host]
			if !ok {
				return nil, fmt.Errorf("unexpected search URL: %s", request.URL)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(payload))}, nil
		})}
		var out, diag bytes.Buffer
		want := "vcpkg (showing 0 of 0)\nConan Center (showing 0 of 0)\nGitHub (showing 0 of 0)\nGitLab.com (showing 0 of 0)\n"
		if err := runSearch(context.Background(), args, &out, &diag, client); err != nil || out.String() != want || diag.Len() != 0 {
			t.Fatalf("empty search got %q, diagnostic %q, error %v", out.String(), diag.String(), err)
		}
	})
	t.Run("all sources unavailable", func(t *testing.T) {
		client := &http.Client{Transport: searchTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
		})}
		var out, diag bytes.Buffer
		err := runSearch(context.Background(), args, &out, &diag, client)
		if err == nil || strings.Count(err.Error(), "HTTP 503") != 4 || out.Len() != 0 {
			t.Fatalf("outage got %q, diagnostic %q, error %v", out.String(), diag.String(), err)
		}
	})
}
