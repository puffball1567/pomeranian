package cppbindings

import (
	"fmt"
	"strings"
)

// Keep each declaration in its lexical namespace for type resolution. Lookup
// may reach it through an enclosing namespace, but the signature probe still
// uses the original requested spelling and lets Clang check name lookup.
func (x discoveryIndex) inlineNamespaceCandidates(symbol string) []discoveryFunction {
	owner, member, qualified := discoveryMemberParts(symbol)
	if !qualified {
		return nil
	}
	var candidates []discoveryFunction
	for _, scope := range x.inlineNamespaceScopes(owner) {
		candidates = append(candidates, x.functions[discoveryQualified(scope, member)]...)
	}
	return candidates
}

// Clang can print a type alias using the public namespace spelling even
// when the declaration itself belongs to an inline namespace.
func (x discoveryIndex) inlineNamespaceAlias(name string) (discoveryAlias, bool, error) {
	owner, member, qualified := discoveryMemberParts(name)
	if !qualified {
		return discoveryAlias{}, false, nil
	}
	var alias discoveryAlias
	found := false
	for _, scope := range x.inlineNamespaceScopes(owner) {
		if candidate, ok := x.aliases[discoveryQualified(scope, member)]; ok {
			if found {
				return discoveryAlias{}, false, fmt.Errorf("ambiguous native type alias %s", name)
			}
			alias, found = candidate, true
		}
	}
	return alias, found, nil
}

func (x discoveryIndex) inlineNamespaceScopes(owner string) []string {
	if len(x.inlineChildren) == 0 {
		return nil
	}
	scopes := []string{""}
	for _, part := range strings.Split(owner, "::") {
		var next []string
		for _, scope := range x.visibleInlineScopes(scopes) {
			candidate := discoveryQualified(scope, part)
			if x.namespaces[candidate] {
				next = append(next, candidate)
			}
		}
		if len(next) == 0 {
			return nil
		}
		scopes = next
	}
	return x.visibleInlineScopes(scopes)
}

func (x discoveryIndex) visibleInlineScopes(roots []string) []string {
	seen := make(map[string]bool)
	var scopes []string
	var add func(string)
	add = func(scope string) {
		if seen[scope] {
			return
		}
		seen[scope] = true
		scopes = append(scopes, scope)
		for _, child := range x.inlineChildren[scope] {
			add(child)
		}
	}
	for _, root := range roots {
		add(root)
	}
	return scopes
}
