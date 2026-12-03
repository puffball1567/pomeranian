package kir

import (
	"fmt"
	"slices"
	"strings"
)

func validateKenbiOwnershipContracts(f Function, exports []Export) error {
	if len(f.KenbiMoves) == 0 && !f.KenbiOwnsResult {
		if f.KenbiOwnershipOverlay {
			return fmt.Errorf("KIR function %s: @contract requires an ownership clause", f.Name)
		}
		return nil
	}
	if f.ForeignCPP != nil || f.ExportC || len(f.TypeParameters) != 0 ||
		slices.ContainsFunc(exports, func(e Export) bool { return e.Symbol == f.Symbol }) {
		directive := "@moves"
		if f.KenbiOwnsResult {
			directive = "@owns"
		}
		if f.KenbiOwnershipOverlay {
			directive = "@contract"
		}
		return fmt.Errorf("KIR function %s: %s requires a private nongeneric source function", f.Name, directive)
	}
	if f.KenbiOwnsResult && !isOwnedScalar(f.Result) {
		return fmt.Errorf("KIR function %s: @owns requires a Box result", f.Name)
	}
	seen := make(map[string]bool, len(f.KenbiMoves))
	for _, name := range f.KenbiMoves {
		if seen[name] {
			return fmt.Errorf("KIR function %s: duplicate @moves parameter: %s", f.Name, name)
		}
		seen[name] = true
		index := slices.IndexFunc(f.Parameters, func(p Value) bool { return p.Name == name })
		if index < 0 {
			return fmt.Errorf("KIR function %s: @moves names an unknown parameter: %s", f.Name, name)
		}
		p := f.Parameters[index]
		if !isOwnedScalar(p.Type) || p.NoConsume || p.Ownership != OwnershipConsume {
			return fmt.Errorf("KIR function %s: @moves requires a consuming Box parameter: %s", f.Name, name)
		}
	}
	return nil
}

func cppOwnershipDefinition(f Function, header string) string {
	if len(f.KenbiMoves) == 0 && !f.KenbiOwnsResult {
		return header
	}
	// Kenbi associates the markers with the function on this physical line.
	// Put every marker beside the definition, after the other contracts.
	line := strings.LastIndexByte(header, '\n') + 1
	if f.KenbiOwnershipOverlay {
		contracts := cppOwnershipOverlay(f)
		if f.KenbiContractPackage != nil {
			contracts = f.KenbiContractPackage.CPPComment() + "\n" + contracts
		}
		return header[:line] + contracts + "\n" + header[line:]
	}
	var result strings.Builder
	result.WriteString(header[:line])
	if f.KenbiOwnsResult {
		result.WriteString("/* @owns */ ")
	}
	for index, parameter := range f.Parameters {
		if slices.Contains(f.KenbiMoves, parameter.Name) {
			fmt.Fprintf(&result, "/* @moves(p%d) */ ", index)
		}
	}
	result.WriteString(header[line:])
	return result.String()
}

func cppOwnershipOverlay(f Function) string {
	var clauses, moves []string
	if f.KenbiOwnsResult {
		clauses = append(clauses, "owns")
	}
	for index, parameter := range f.Parameters {
		if slices.Contains(f.KenbiMoves, parameter.Name) {
			moves = append(moves, fmt.Sprintf("p%d", index))
		}
	}
	if len(moves) != 0 {
		clauses = append(clauses, "moves: "+strings.Join(moves, " "))
	}
	return "// @contract " + f.Symbol + " { " + strings.Join(clauses, ", ") + " }"
}

// KenbiOwnershipContractCounts returns the expected move and result contracts
// in the generated translation unit.
func (m Module) KenbiOwnershipContractCounts() (moves, owns int) {
	for _, f := range m.Functions {
		moves += len(f.KenbiMoves)
		if f.KenbiOwnsResult {
			owns++
		}
	}
	return moves, owns
}

// KenbiOwnershipOverlayCount counts obligations emitted through named contracts.
func (m Module) KenbiOwnershipOverlayCount() (count int) {
	for _, f := range m.Functions {
		if f.KenbiOwnershipOverlay {
			count += len(f.KenbiMoves)
			if f.KenbiOwnsResult {
				count++
			}
		}
	}
	return count
}
