package kir

import (
	"fmt"
	"slices"
)

func (m Module) koichiroBoxEscapeTypes() []Type {
	var types []Type
	var visit func([]Statement)
	visit = func(body []Statement) {
		for _, s := range body {
			if s.KoichiroEscapes && validKoichiroBoxAllocation(s) {
				payload, _ := ownedScalarElement(s.Type)
				types = append(types, payload)
			}
			for _, nested := range statementBodies(s) {
				visit(nested)
			}
		}
	}
	for _, f := range m.Functions {
		visit(f.Body)
	}
	slices.Sort(types)
	return slices.Compact(types)
}

// KoichiroBoxEscapeIDs identifies the concrete compiler-owned hand-offs.
func (m Module) KoichiroBoxEscapeIDs() []string {
	return boxPayloadIDs(m.koichiroBoxEscapeTypes())
}

// The store declares where ownership leaves its scope. The bridge declares
// the caller's new obligation, which is discharged by the Box constructor.
func cppKoichiroBoxEscapeHelpers(payload Type) string {
	return fmt.Sprintf(`
static void kir_box_store_escape_%[1]s(%[2]s** out, %[2]s&& value) noexcept {
  // @mem kir_box_escape_origin_%[1]s { free: delete, owner: kir_box_escaped_%[1]s }
  %[2]s* kir_box_escaped_%[1]s = new (std::nothrow) %[2]s(std::move(value));
  *out = kir_box_escaped_%[1]s; // @escapes
}

// @owns(*out)
static void kir_box_supply_escape_%[1]s(%[2]s** out, %[2]s&& value) noexcept {
  kir_box_store_escape_%[1]s(out, std::move(value));
}

// @adopts(payload)
static %[3]s kir_box_accept_escape_%[1]s(%[2]s* payload) noexcept {
  return %[3]s::kir_from_adopted_payload(payload);
}

static %[3]s kir_box_from_escape_%[1]s(%[2]s value) noexcept {
  %[2]s* kir_box_received_%[1]s = nullptr;
  // @mem kir_box_escape_receiver_%[1]s { free: delete, owner: kir_box_received_%[1]s }
  kir_box_supply_escape_%[1]s(&kir_box_received_%[1]s, std::move(value));
  if (!kir_box_received_%[1]s) kir_trap();
  return kir_box_accept_escape_%[1]s(kir_box_received_%[1]s);
}
`, boxAdoptionID(payload), cppType(payload), cppType(OwnedScalarType(payload)))
}
