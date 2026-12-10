package kir

import (
	"encoding/hex"
	"fmt"
	"slices"
)

func validFreshBoxInsertion(s Statement, operation string, arity int) bool {
	if (s.Op != "declare" && s.Op != "discard") || s.Value == nil ||
		s.KoichiroCopy || s.KoichiroMem || s.KoichiroAllocator || s.KoichiroMove || len(s.KoichiroCalls) != 0 {
		return false
	}
	e := s.Value
	return e.Op == operation && len(e.Arguments) == arity &&
		e.Arguments[arity-1].Op == "owned-new" && len(e.Arguments[arity-1].Arguments) == 1
}

func (m Module) koichiroBoxInsertionTypes(marked func(Statement) bool, operation string, arity int) []Type {
	var payloads []Type
	var visit func([]Statement)
	visit = func(body []Statement) {
		for _, s := range body {
			if marked(s) && validFreshBoxInsertion(s, operation, arity) {
				if payload, ok := ownedScalarElement(s.Value.Arguments[arity-1].Type); ok {
					payloads = append(payloads, payload)
				}
			}
			for _, nested := range statementBodies(s) {
				visit(nested)
			}
		}
	}
	for _, f := range m.Functions {
		visit(f.Body)
	}
	slices.Sort(payloads)
	return slices.Compact(payloads)
}

func (m Module) koichiroBoxAdoptionTypes() []Type {
	return m.koichiroBoxInsertionTypes(func(s Statement) bool { return s.KoichiroAdopts }, "dynamic-box-push", 2)
}

func boxAdoptionID(payload Type) string {
	return hex.EncodeToString([]byte(payload))
}

// KoichiroBoxAdoptionIDs identifies each concrete C++ ownership hand-off.
func (m Module) KoichiroBoxAdoptionIDs() []string {
	return boxPayloadIDs(m.koichiroBoxAdoptionTypes())
}

func boxPayloadIDs(payloads []Type) []string {
	ids := make([]string, 0, len(payloads))
	for _, payload := range payloads {
		ids = append(ids, boxAdoptionID(payload))
	}
	return ids
}

const cppKoichiroBoxAdoptionFactory = `  static kir_owned_scalar kir_from_adopted_payload(T* payload) noexcept {
    return kir_owned_scalar(payload, kir_checked_allocation_tag{});
  }
`

// Emit a concrete sink so Koichiro resolves the @adopts contract at the call site.
func cppKoichiroBoxAdoptionHelpers(payload Type) string {
	return fmt.Sprintf(`
// @adopts(payload)
static void kir_adopt_box_%[1]s(%[2]s& target, %[3]s* payload) noexcept {
  target.push_back(%[4]s::kir_from_adopted_payload(payload));
}

static bool kir_push_adopted_box_%[1]s(%[2]s& target, %[3]s value) noexcept {
  // @mem kir_box_adoption_%[1]s { free: delete, owner: kir_adopted_payload_%[1]s }
  %[3]s* kir_adopted_payload_%[1]s = new (std::nothrow) %[3]s(std::move(value));
  if (!kir_adopted_payload_%[1]s) kir_trap();
  if (target.size() == target.max_size()) {
    delete kir_adopted_payload_%[1]s;
    return false;
  }
  kir_adopt_box_%[1]s(target, kir_adopted_payload_%[1]s);
  return true;
}
`, boxAdoptionID(payload), cppType(DynamicArrayType(OwnedScalarType(payload))),
		cppType(payload), cppType(OwnedScalarType(payload)))
}

func emitCPPStatementValue(s Statement, e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	if s.KoichiroVariant {
		return emitCPPKoichiroVariantRead(e, bindings, functions, effects)
	}
	if s.KoichiroArena || s.KoichiroArenaAlloc {
		return emitCPPArrayArena(s.KoichiroArenaAlloc, e, bindings, functions, effects)
	}
	if !s.KoichiroAdopts && !s.KoichiroGotoFinally {
		return emitCPPExpressionWithEffects(e, bindings, functions, effects)
	}
	receiver, err := emitCPPExpressionWithEffects(e.Arguments[0], bindings, functions, effects)
	if err != nil {
		return "", err
	}
	box := e.Arguments[len(e.Arguments)-1]
	payload, _ := ownedScalarElement(box.Type)
	value, err := emitCPPExpressionWithEffects(box.Arguments[0], bindings, functions, effects)
	if err != nil {
		return "", err
	}
	value = cppCoerce(payload, box.Arguments[0].Type, value)
	if s.KoichiroGotoFinally {
		position, err := emitCPPExpressionWithEffects(e.Arguments[1], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		return emitCPPBoxFinallyInsertion(payload, receiver, position, value), nil
	}
	// Stage the receiver before evaluating the Box payload, as for ordinary
	// push. The existing ownership check still governs both operands.
	return fmt.Sprintf("([&]() noexcept -> bool { auto&& kir_box_receiver = %s; return kir_push_adopted_box_%s(kir_box_receiver, %s); }())",
		receiver, boxAdoptionID(payload), value), nil
}
