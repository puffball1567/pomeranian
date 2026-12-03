package kir

import (
	"fmt"
	"strings"
)

// ScalarRefType is an optional read-only, non-owning observation. It never
// outlives its lexical owner and cannot be stored in aggregates or returned.
func ScalarRefType(element Type) Type { return Type("ref:" + string(element)) }
func scalarRefElement(typ Type) (Type, bool) {
	element, ok := strings.CutPrefix(string(typ), "ref:")
	if !ok {
		return "", false
	}
	t, valid := ownedScalarElement(Type("owned:" + element))
	return t, valid
}
func isScalarRef(t Type) bool { _, ok := scalarRefElement(t); return ok }
func scalarRefReadType(element Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: element}})
}

func validateScalarReference(e Expression) error {
	if len(e.TypeArguments) != 0 {
		return fmt.Errorf("reference operations require concrete payloads")
	}
	if e.Op == "ref-nil" {
		if !isScalarRef(e.Type) || len(e.Arguments) != 0 {
			return fmt.Errorf("ref-nil requires a Ref type and no operands")
		}
		return nil
	}
	count := 1
	if e.Op == "ref-equal" {
		count = 2
	}
	if len(e.Arguments) != count {
		return fmt.Errorf("reference operation has incorrect argument count")
	}
	first := e.Arguments[0]
	if e.Op == "ref-new" {
		element, ok := ownedScalarElement(first.Type)
		_, stable := scalarReferenceOwnerRoot(first)
		if !ok || !stable || e.Type != ScalarRefType(element) {
			return fmt.Errorf("ref-new requires a matching Box variable or stable Box field, not a temporary or selected projection")
		}
		return nil
	}
	element, ok := scalarRefElement(first.Type)
	if !ok {
		return fmt.Errorf("reference operation requires a Ref operand")
	}
	if e.Op == "ref-read" {
		if e.Type != scalarRefReadType(element) {
			return fmt.Errorf("ref-read requires a checked scalar result record")
		}
	} else if e.Type != TypeBool || e.Op == "ref-equal" && e.Arguments[1].Type != first.Type {
		return fmt.Errorf("reference presence/equality requires matching payloads and a boolean result")
	}
	return nil
}

func moduleUsesScalarRefs(m Module) bool {
	found := false
	var body func([]Statement)
	body = func(statements []Statement) {
		for _, s := range statements {
			found = found || isScalarRef(s.Type)
			for _, nested := range statementBodies(s) {
				body(nested)
			}
		}
	}
	for _, f := range m.Functions {
		found = found || isScalarRef(f.Result)
		for _, p := range f.Parameters {
			found = found || isScalarRef(p.Type)
		}
		body(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || isScalarRef(e.Type)
			for _, t := range e.TypeArguments {
				found = found || isScalarRef(t)
			}
		})
	}
	return found
}
