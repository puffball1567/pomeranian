package kir

import (
	"fmt"
	"maps"
	"slices"
)

// KenbiCallsCount is the number of local target-set obligations in the unit.
func (m Module) KenbiCallsCount() int {
	count := 0
	for _, f := range m.Functions {
		count += countKenbiCalls(f.Body)
	}
	return count
}

func countKenbiCalls(body []Statement) int {
	count := 0
	for _, s := range body {
		if len(s.KenbiCalls) != 0 {
			count++
		}
		for _, nested := range statementBodies(s) {
			count += countKenbiCalls(nested)
		}
	}
	return count
}

func validateKenbiCalls(f Function, body []Statement, active map[string][]string, functions map[string]Function) error {
	active = maps.Clone(active)
	for _, s := range body {
		targets := active[s.Name]
		if len(s.KenbiCalls) != 0 {
			if s.Op != "declare" || !isFunctionValue(s.Type) {
				return fmt.Errorf("KIR function %s: @calls requires a local callback declaration", f.Name)
			}
			seen := make(map[string]bool, len(s.KenbiCalls))
			for _, name := range s.KenbiCalls {
				if seen[name] {
					return fmt.Errorf("KIR function %s: duplicate @calls target %s", f.Name, name)
				}
				reference := Expression{Op: "function-ref", Type: s.Type, Target: name}
				if err := validateFunctionValueForFunction(f, reference, functions); err != nil {
					return fmt.Errorf("KIR function %s: @calls target %s: %w", f.Name, name, err)
				}
				seen[name] = true
			}
			targets = s.KenbiCalls
			if active == nil {
				active = make(map[string][]string)
			}
			active[s.Name] = targets
		}
		if len(targets) != 0 && (s.Op == "declare" || s.Op == "assign") {
			if s.Value == nil || s.Value.Op != "function-ref" || len(s.Value.TypeArguments) != 0 {
				return fmt.Errorf("KIR function %s: @calls requires a direct named function on every write to the callback", f.Name)
			}
			if !slices.Contains(targets, s.Value.Target) {
				return fmt.Errorf("KIR function %s: target %s is outside the declared @calls set", f.Name, functions[s.Value.Target].Name)
			}
		}
		for _, nested := range statementBodies(s) {
			if err := validateKenbiCalls(f, nested, active, functions); err != nil {
				return err
			}
		}
	}
	return nil
}
