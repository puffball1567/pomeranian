package sourcepackages

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type SearchResult struct {
	Name, Description, Repository string
}

// Search reads the configured catalog and ranks its entries locally.
func Search(ctx context.Context, directory, location string, query []string) ([]SearchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if location == "" {
		return nil, fmt.Errorf("set sourceRegistry in the project file to search source packages")
	}
	registry, err := readSourceRegistry(ctx, directory, location)
	if err != nil {
		return nil, err
	}
	return registry.search(query), ctx.Err()
}

type rankedPackage struct {
	result     SearchResult
	foldedName string
	exact      int
	matches    wordMatches
}

type wordMatches struct {
	names, prefixes, keywords int
}

func (r *sourceRegistry) search(query []string) []SearchResult {
	words := strings.Fields(strings.ToLower(strings.Join(query, " ")))
	phrase := strings.Join(words, " ")
	var hits []rankedPackage
	for name, pkg := range r.packages {
		normalized := strings.ToLower(name)
		description := strings.Join(strings.FieldsFunc(pkg.Description, func(character rune) bool {
			return unicode.IsSpace(character) || unicode.IsControl(character) || unicode.Is(unicode.Bidi_Control, character)
		}), " ")
		matches, found := searchTerms(words, normalized,
			strings.ToLower(strings.Join(pkg.Keywords, "\x00")), strings.ToLower(description))
		if !found {
			continue
		}
		exact := 0
		if normalized == phrase {
			exact = 1
		}
		result := SearchResult{Name: name, Description: description, Repository: pkg.Repository}
		hits = append(hits, rankedPackage{result, normalized, exact, matches})
	}
	slices.SortFunc(hits, func(a, b rankedPackage) int {
		return cmp.Or(cmp.Compare(b.exact, a.exact), cmp.Compare(b.matches.names, a.matches.names),
			cmp.Compare(b.matches.prefixes, a.matches.prefixes), cmp.Compare(b.matches.keywords, a.matches.keywords),
			strings.Compare(a.foldedName, b.foldedName), strings.Compare(a.result.Name, b.result.Name))
	})
	results := make([]SearchResult, 0, len(hits))
	for _, hit := range hits {
		results = append(results, hit.result)
	}
	return results
}

func searchTerms(words []string, name, keywords, description string) (wordMatches, bool) {
	var matches wordMatches
	for _, word := range words {
		switch {
		case strings.HasPrefix(name, word):
			matches.names++
			matches.prefixes++
		case strings.Contains(name, word):
			matches.names++
		case strings.Contains(keywords, word):
			matches.keywords++
		case strings.Contains(description, word):
			// The term matched without contributing to name or keyword rank.
		default:
			return wordMatches{}, false
		}
	}
	return matches, true
}
