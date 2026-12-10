package cppbindings

import (
	"fmt"
	"go-to-nim/kir"
	"strings"
)

func discoveryMemberAccess(parent, member string) string {
	if parent != "public" {
		return parent
	}
	return member
}

func (x discoveryIndex) classValueType(header, identity string) (kir.Type, bool, error) {
	c, found := x.classes[identity]
	if !found {
		return "", false, nil
	}
	if c.access != "public" {
		return "", true, fmt.Errorf("native class is not public: %s", identity)
	}
	return kir.NativeObjectType(header, identity), true, nil
}

// An alias may qualify a nested class, enum, alias or member. The resolver
// follows the longest known qualifier and keeps the target's lexical scope.
func (x discoveryIndex) qualifiedAlias(name string) (discoveryAlias, bool) {
	for at := strings.LastIndex(name, "::"); at >= 0; at = strings.LastIndex(name[:at], "::") {
		if a, found := x.aliases[name[:at]]; found {
			if !validDiscoveryTypeName(strings.TrimPrefix(a.spelling, "::")) {
				return discoveryAlias{}, false
			}
			a.spelling += name[at:]
			return a, true
		}
	}
	return discoveryAlias{}, false
}

func (x discoveryIndex) memberCandidates(symbol string) ([]discoveryFunction, error) {
	if candidates := x.inlineNamespaceCandidates(symbol); len(candidates) != 0 {
		return candidates, nil
	}
	if direct := x.functions[symbol]; len(direct) != 0 {
		return direct, nil
	}
	owner, member, found := discoveryMemberParts(symbol)
	if !found {
		return nil, nil
	}
	resolved, err := x.resolveAliasAccess(owner, "", true)
	if err != nil {
		return nil, err
	}
	canonical := strings.TrimPrefix(resolved.spelling, "::")
	if _, ok := kir.NativeScalarConversionType(member); ok {
		return x.scalarConversionCandidates(canonical, member), nil
	}
	candidates := append([]discoveryFunction(nil), x.functions[discoveryQualified(canonical, member)]...)
	// Alias::Alias is also a constructor selector. Keep any same-named native
	// member as a candidate so the ordinary overload checks detect ambiguity.
	nativeName := discoveryShortName(canonical)
	if member == discoveryShortName(owner) && member != nativeName {
		candidates = append(candidates, x.functions[discoveryQualified(canonical, nativeName)]...)
	}
	return candidates, nil
}
