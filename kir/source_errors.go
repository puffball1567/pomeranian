package kir

import (
	"fmt"
	"slices"
)

func bodyUsesSourceErrors(body []Statement) bool {
	for _, s := range body {
		if s.Op == "throw" || s.Op == "try" {
			return true
		}
		for _, nested := range statementBodies(s) {
			if bodyUsesSourceErrors(nested) {
				return true
			}
		}
	}
	return false
}
func moduleUsesSourceErrors(m Module) bool {
	for _, f := range m.Functions {
		if f.Throws || bodyUsesSourceErrors(f.Body) {
			return true
		}
	}
	return false
}

// A typed catch handles every source error from its protected body. Native
// exceptions and runtime traps are outside this effect and are never inferred
// to be handled by a source catch.
func escapingSourceErrors(body []Statement, effects map[string]bool) bool {
	for _, s := range body {
		if s.Op == "try" {
			if escapingSourceErrors(s.Else, effects) {
				return true
			}
			continue
		}
		if statementMayRaiseSourceError(s, func(target string) bool { return effects[target] }) {
			return true
		}
		for _, nested := range statementBodies(s) {
			if escapingSourceErrors(nested, effects) {
				return true
			}
		}
	}
	return false
}

func statementMayRaiseSourceError(s Statement, raises func(string) bool) bool {
	if s.Op == "throw" {
		return true
	}
	found := false
	walkStatementInputs(s, func(e Expression) {
		if (e.Op == "call" || borrowedArrayAlgorithm(e.Op)) && raises(e.Target) {
			found = true
		}
	})
	return found
}

func validateSourceErrors(m Module) error {
	if !moduleUsesSourceErrors(m) {
		return nil
	}
	effects := map[string]bool{}
	for {
		changed := false
		for _, f := range m.Functions {
			if !effects[f.Symbol] && escapingSourceErrors(f.Body, effects) {
				effects[f.Symbol] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for _, f := range m.Functions {
		if f.Throws != effects[f.Symbol] {
			return fmt.Errorf("source error effect mismatch in %s", f.Name)
		}
		if len(f.TypeParameters) != 0 && (f.Throws || bodyUsesSourceErrors(f.Body)) {
			return fmt.Errorf("source errors in generic functions are not connected")
		}
		if !f.Throws {
			continue
		}
		if f.Result != TypeVoid || f.ExportC || f.ForeignCPP != nil {
			return fmt.Errorf("escaping source errors require a private void function: %s", f.Name)
		}
		for _, p := range f.Parameters {
			guardedBox := isOwnedScalar(p.Type) && p.Ownership == OwnershipConsume && slices.Contains(f.KoichiroFrees, p.Name)
			if !guardedBox && (!taskScalar(p.Type) || p.Ownership != OwnershipValue) {
				return fmt.Errorf("throwing function parameters require copied scalars or @frees Box parameters: %s", f.Name)
			}
		}
	}
	return nil
}

func validateTry(function Function, s Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic, inLoop, inSwitch bool) (bool, error) {
	if s.Name == "" || s.Type != TypeI64 || s.Value != nil || s.Condition != nil || len(s.Then) != 0 {
		return false, fmt.Errorf("try requires an int64 catch binding, protected body and handler")
	}
	if _, exists := scope[s.Name]; exists {
		return false, fmt.Errorf("catch binding conflicts with an existing KIR name")
	}
	for name, typ := range scope {
		if !isOwnershipBearing(typ) && !isScalarRef(typ) {
			continue
		}
		for _, body := range [][]Statement{s.Body, s.Else} {
			if statementsAssignName(body, name) || statementsConsumeName(body, name, functions) {
				return false, fmt.Errorf("try/catch cannot rebind or consume outer owner %s before exceptional ownership joins are connected", name)
			}
		}
	}
	if _, err := validateStatements(function, s.Body, copyScope(scope), functions, intrinsics, false, inLoop, inSwitch); err != nil {
		return false, err
	}
	handler := copyScope(scope)
	handler[s.Name] = TypeI64
	if _, err := validateStatements(function, s.Else, handler, functions, intrinsics, false, inLoop, inSwitch); err != nil {
		return false, err
	}
	return !StatementFallsThrough(s), nil
}

const cppSourceErrorPrelude = `
struct kir_source_error { std::int64_t value; };

`
