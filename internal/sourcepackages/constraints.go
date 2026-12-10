package sourcepackages

import (
	"fmt"
	"strings"
)

type constraint [][]comparison

type comparison struct {
	operator string
	version  version
}

func parseConstraint(text string) (constraint, error) {
	var result constraint
	for _, alternative := range strings.Split(text, "||") {
		terms := strings.Fields(alternative)
		if len(terms) == 0 {
			return nil, fmt.Errorf("empty version constraint in %q", text)
		}
		group := make([]comparison, 0, len(terms))
		for i := 0; i < len(terms); i++ {
			if terms[i] == "*" {
				group = append(group, comparison{operator: "*"})
				continue
			}
			operator, value := splitComparison(terms[i])
			if value == "" && i+1 < len(terms) {
				i++
				value = terms[i]
			}
			selected, ok := parseVersion(value)
			if !ok {
				return nil, fmt.Errorf("invalid version %q in requirement %q", value, text)
			}
			group = append(group, comparison{operator: operator, version: selected})
		}
		result = append(result, group)
	}
	return result, nil
}

func splitComparison(term string) (string, string) {
	for _, operator := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
		if value, found := strings.CutPrefix(term, operator); found {
			return operator, value
		}
	}
	return "=", term
}

func (c constraint) allows(v version) bool {
	for _, group := range c {
		if matchesComparisons(group, v) {
			return true
		}
	}
	return false
}

func matchesComparisons(group []comparison, v version) bool {
	eligible := v.prerelease == ""
	for _, term := range group {
		if !term.matches(v) {
			return false
		}
		// Opt into prereleases for the explicitly named version triplet.
		if term.version.prerelease != "" && term.version.core == v.core {
			eligible = true
		}
	}
	return eligible
}

func (c comparison) matches(v version) bool {
	if c.operator == "*" {
		return true
	}
	base := c.version
	order := v.compare(base)
	switch c.operator {
	case "=":
		return order == 0 && (base.build == "" || base.build == v.build)
	case ">":
		return order > 0
	case ">=":
		return order >= 0
	case "<":
		return order < 0
	case "<=":
		return order <= 0
	case "~":
		return order >= 0 && v.core[0] == base.core[0] && v.core[1] == base.core[1]
	case "^":
		return order >= 0 && belowCaretCeiling(v, base)
	}
	return false
}

func belowCaretCeiling(v, base version) bool {
	for i, part := range base.core {
		if v.core[i] != part {
			return false
		}
		if part != "0" {
			return true
		}
	}
	return true
}
