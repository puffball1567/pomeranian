package sourcepackagecli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func searchGitHub(ctx context.Context, client *http.Client, query string) (searchMatches, error) {
	const endpoint = "https://api.github.com/search/repositories"
	var results struct {
		Total      int  `json:"total_count"`
		Incomplete bool `json:"incomplete_results"`
		Items      []struct {
			Name        string `json:"full_name"`
			Description string `json:"description"`
			URL         string `json:"html_url"`
		} `json:"items"`
	}
	params := url.Values{"q": {query + " is:public"}, "per_page": {"100"}}
	if _, err := fetchSearchJSON(ctx, client, endpoint, params, &results); err != nil {
		return searchMatches{}, err
	}
	if results.Items == nil || results.Total < len(results.Items) {
		return searchMatches{}, fmt.Errorf("invalid GitHub repository results")
	}
	hits := make([]searchHit, 0, len(results.Items))
	for _, item := range results.Items {
		hits = append(hits, searchHit{name: item.Name, description: item.Description, location: publicResultURL(item.URL, "github.com")})
	}
	return searchMatches{hits: hits, total: results.Total, incomplete: results.Incomplete}, nil
}

func searchGitLab(ctx context.Context, client *http.Client, query string) (searchMatches, error) {
	const endpoint = "https://gitlab.com/api/v4/projects"
	var results []struct {
		Name        string `json:"path_with_namespace"`
		Description string `json:"description"`
		URL         string `json:"web_url"`
	}
	params := url.Values{
		"search": {query}, "visibility": {"public"}, "simple": {"true"},
		"order_by": {"star_count"}, "sort": {"desc"}, "per_page": {"100"},
	}
	header, err := fetchSearchJSON(ctx, client, endpoint, params, &results)
	if err != nil {
		return searchMatches{}, err
	}
	if results == nil {
		return searchMatches{}, fmt.Errorf("invalid GitLab project results")
	}
	hits := make([]searchHit, 0, len(results))
	for _, item := range results {
		hits = append(hits, searchHit{name: item.Name, description: item.Description, location: publicResultURL(item.URL, "gitlab.com")})
	}
	total, err := strconv.Atoi(header.Get("X-Total"))
	if err == nil && total >= len(hits) {
		return searchMatches{hits: hits, total: total}, nil
	}
	morePages := header.Get("X-Next-Page") != "" || strings.Contains(header.Get("Link"), `rel="next"`)
	return searchMatches{hits: hits, total: len(hits), incomplete: morePages || len(hits) == 100}, nil
}
