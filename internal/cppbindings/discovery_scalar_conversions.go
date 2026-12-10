package cppbindings

import (
	"go-to-nim/kir"
	"strings"
)

// A conversion type may itself contain ::. Split at the operator boundary,
// not at a namespace component in its scalar result type.
func discoveryMemberParts(symbol string) (string, string, bool) {
	at := strings.Index(symbol, "::operator ")
	if at < 0 {
		at = strings.LastIndex(symbol, "::")
	}
	if at < 0 {
		return "", "", false
	}
	return symbol[:at], symbol[at+2:], true
}

func (x discoveryIndex) scalarConversionCandidates(owner, member string) []discoveryFunction {
	want, ok := kir.NativeScalarConversionType(member)
	if !ok {
		return nil
	}
	types, err := x.scalarTypes()
	if err != nil {
		return nil
	}
	var candidates []discoveryFunction
	for key, group := range x.functions {
		if !strings.HasPrefix(key, owner+"::operator ") {
			continue
		}
		for _, c := range group {
			if c.owner != owner || c.node.Kind != "CXXConversionDecl" {
				continue
			}
			result, _, _, _, err := discoveryMemberType(c.node.Type.Qual, x.verifyComputedNoexcept)
			if err != nil {
				continue
			}
			canonical, err := x.canonical(result, c.scope)
			if err != nil || types[canonical] != want {
				continue
			}
			// Normalize the selected declaration to the public scalar spelling,
			// using the same target probes as ordinary signature discovery.
			c.node.Name = member
			candidates = append(candidates, c)
		}
	}
	return candidates
}
