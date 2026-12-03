package cppbindings

import "sort"

// Headers returns independent, sorted native header paths from validated
// contracts. The caller decides how those names resolve on the filesystem.
func (c *Catalog) Headers() []string {
	seen := map[string]bool{}
	for _, library := range c.libraries {
		for _, function := range library {
			seen[function.ForeignCPP.Header] = true
		}
	}
	var result []string
	for header := range seen {
		result = append(result, header)
	}
	sort.Strings(result)
	return result
}
