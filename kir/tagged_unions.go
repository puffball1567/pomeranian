package kir

import (
	"fmt"
	"slices"
	"strings"
)

// TaggedUnionInfo returns the concrete, trivially copyable member types.
func TaggedUnionInfo(t Type) (first, second Type, ok bool) {
	body, ok := strings.CutPrefix(string(t), "union:")
	if !ok {
		return "", "", false
	}
	a, b, separated := strings.Cut(body, ":")
	first, second = Type(a), Type(b)
	return first, second, separated && unionScalar(first) && unionScalar(second)
}

func unionScalar(t Type) bool { return t == TypeBool || isRuntimeInteger(t) }

func isTaggedUnion(t Type) bool {
	_, _, ok := TaggedUnionInfo(t)
	return ok
}

func taggedUnionOperation(op string) bool {
	switch op {
	case "union-first", "union-second", "union-is-first", "union-read-first", "union-read-second":
		return true
	}
	return false
}

func validateTaggedUnion(e Expression) error {
	if len(e.Arguments) != 1 || len(e.TypeArguments) != 0 ||
		e.Name != "" || e.Value != "" || e.Operator != "" || e.Target != "" || e.Intrinsic != "" {
		return fmt.Errorf("invalid Union operation")
	}
	input := e.Arguments[0].Type
	switch e.Op {
	case "union-first", "union-second":
		first, second, ok := TaggedUnionInfo(e.Type)
		if ok && (e.Op == "union-first" && input == first || e.Op == "union-second" && input == second) {
			return nil
		}
	case "union-is-first", "union-read-first", "union-read-second":
		first, second, ok := TaggedUnionInfo(input)
		if ok && (e.Op == "union-is-first" && e.Type == TypeBool ||
			e.Op == "union-read-first" && e.Type == dynamicArrayResult(first) ||
			e.Op == "union-read-second" && e.Type == dynamicArrayResult(second)) {
			return nil
		}
	}
	return fmt.Errorf("Union operand or result does not match the selected member")
}

const cppTaggedUnionCarrier = `
template<class A, class B> struct kir_tagged_union {
  unsigned char tag = 1;
  union { A first{}; B second; } payload;
};
`

type unionProjection struct {
	unionType Type
	result    Type
	member    string
	tag       int
}

func taggedUnionProjection(e Expression) unionProjection {
	member, tag := "first", 1
	if e.Op == "union-read-second" {
		member, tag = "second", 2
	}
	return unionProjection{e.Arguments[0].Type, e.Type, member, tag}
}

func (p unionProjection) id() string {
	first, second, _ := TaggedUnionInfo(p.unionType)
	return fmt.Sprintf("union_%s_%s_%s", p.member, first, second)
}

func (p unionProjection) cpp() string {
	return fmt.Sprintf(`
// @variant(item->payload.%[4]s: item->tag == %[5]d)
static %[1]s kir_variant_project_%[2]s(const %[3]s* item) noexcept {
  if (item->tag == %[5]d) {
    const auto value = item->payload.%[4]s;
    return %[1]s{true, value};
  }
  return %[1]s{};
}
`, cppType(p.result), p.id(), cppType(p.unionType), p.member, p.tag)
}

func (m Module) taggedUnionProjections() []unionProjection {
	projected := map[string]unionProjection{}
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if e.Op == "union-read-first" || e.Op == "union-read-second" {
				p := taggedUnionProjection(e)
				projected[p.id()] = p
			}
		})
	}
	projections := make([]unionProjection, 0, len(projected))
	for _, p := range projected {
		projections = append(projections, p)
	}
	slices.SortFunc(projections, func(a, b unionProjection) int { return strings.Compare(a.id(), b.id()) })
	return projections
}

func emitCPPTaggedUnion(e Expression, argument string) string {
	switch e.Op {
	case "union-first":
		return cppType(e.Type) + "{1, {.first = " + argument + "}}"
	case "union-second":
		return cppType(e.Type) + "{2, {.second = " + argument + "}}"
	case "union-is-first":
		return "((" + argument + ").tag == 1)"
	default:
		p := taggedUnionProjection(e)
		return "([](const " + cppType(p.unionType) + "& item) noexcept { return kir_variant_project_" +
			p.id() + "(&item); }(" + argument + "))"
	}
}
