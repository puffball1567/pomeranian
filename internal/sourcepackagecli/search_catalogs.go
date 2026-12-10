package sourcepackagecli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

func searchVcpkg(ctx context.Context, client *http.Client, query string) (searchMatches, error) {
	const endpoint = "https://raw.githubusercontent.com/microsoft/vcpkg/master/versions/baseline.json"
	var index struct {
		Default map[string]struct {
			Baseline    string `json:"baseline"`
			PortVersion int    `json:"port-version"`
		} `json:"default"`
	}
	if _, err := fetchSearchJSON(ctx, client, endpoint, nil, &index); err != nil {
		return searchMatches{}, err
	}
	if index.Default == nil {
		return searchMatches{}, fmt.Errorf("vcpkg registry has no default baseline")
	}
	words := strings.Fields(strings.ToLower(query))
	var hits []searchHit
	for name, version := range index.Default {
		if !matchesCatalogName(name, words) {
			continue
		}
		label := version.Baseline
		if version.PortVersion > 0 {
			label = fmt.Sprintf("%s#%d", label, version.PortVersion)
		}
		hits = append(hits, searchHit{
			name: name, description: label, installReference: "vcpkg:" + name,
			location: "https://vcpkg.io/en/package/" + url.PathEscape(name) + ".html",
		})
	}
	return catalogMatches(hits, query), nil
}

func searchConan(ctx context.Context, client *http.Client, query string) (searchMatches, error) {
	const endpoint = "https://center2.conan.io/v2/conans/search"
	term, _, _ := strings.Cut(strings.ToLower(query), " ")
	pattern := "*"
	if term != "" {
		pattern += term + "*"
	}
	var index struct {
		Results []string `json:"results"`
	}
	if _, err := fetchSearchJSON(ctx, client, endpoint, url.Values{"q": {pattern}}, &index); err != nil {
		return searchMatches{}, err
	}
	if index.Results == nil {
		return searchMatches{}, fmt.Errorf("Conan Center response has no recipes list")
	}
	words := strings.Fields(strings.ToLower(query))
	seen := make(map[string]bool)
	var hits []searchHit
	for _, reference := range index.Results {
		name, _, found := strings.Cut(reference, "/")
		if !found || name == "" || seen[name] || !matchesCatalogName(name, words) {
			continue
		}
		seen[name] = true
		hits = append(hits, searchHit{name: name, location: "https://conan.io/center/recipes/" + url.PathEscape(name)})
	}
	return catalogMatches(hits, query), nil
}

func matchesCatalogName(name string, words []string) bool {
	for _, word := range words {
		if !strings.Contains(name, word) {
			return false
		}
	}
	return true
}

func catalogMatches(hits []searchHit, query string) searchMatches {
	query = strings.ToLower(query)
	slices.SortFunc(hits, func(a, b searchHit) int {
		rankA, rankB := nameRank(a.name, query), nameRank(b.name, query)
		if rankA != rankB {
			return cmp.Compare(rankB, rankA)
		}
		if rankA == 1 {
			return cmp.Or(cmp.Compare(len(a.name), len(b.name)), strings.Compare(a.name, b.name))
		}
		return strings.Compare(a.name, b.name)
	})
	return searchMatches{hits: hits, total: len(hits)}
}

func nameRank(name, query string) int {
	if name == query {
		return 2
	}
	if query != "" && strings.HasPrefix(name, query) {
		return 1
	}
	return 0
}
