package kir

import (
	"fmt"
	"strconv"
	"strings"
)

func (f Function) hasSourceContracts() bool {
	return f.MustUseResult || f.NoSourceThrow || f.hasParameterInvariants() || len(f.ReferenceEffects) != 0 ||
		len(f.KoichiroMoves) != 0 || len(f.KoichiroFrees) != 0 || f.KoichiroOwnsResult
}

func (f Function) hasParameterInvariants() bool {
	return len(f.ParameterMinimums) != 0 || len(f.ParameterOrders) != 0
}

func contractInteger(typ Type) bool {
	bits, signed := integerTypeWidth(typ)
	// Koichiro carries numeric bounds in signed values. Every value of these
	// types is representable, including the maximum uint32.
	return bits != 0 && (bits < 64 || signed)
}

func validateParameterMinimum(p Value, bound string) error {
	if !contractInteger(p.Type) || p.Ownership != OwnershipValue {
		return fmt.Errorf("@invariant requires a supported by-value fixed-width integer parameter: %s", p.Name)
	}
	bits := 64
	if p.Type == TypeI64 {
		bits = 32
	}
	minimum, err := strconv.ParseInt(bound, 10, bits)
	if err != nil || strconv.FormatInt(minimum, 10) != bound {
		if p.Type == TypeI64 {
			return fmt.Errorf("@invariant lower bound must be a signed 32-bit decimal integer")
		}
		return fmt.Errorf("@invariant lower bound must be a decimal integer in the range of %s", p.Type)
	}
	if err := validateIntegerConstant(p.Type, bound); err != nil {
		return fmt.Errorf("@invariant lower bound: %w", err)
	}
	return nil
}

func validateSourceContracts(f Function, exports []Export) error {
	if f.MustUseResult && f.Result == TypeVoid {
		return fmt.Errorf("KIR function %s: @must_use requires a nonvoid result", f.Name)
	}
	if f.NoSourceThrow && f.Throws {
		return fmt.Errorf("KIR function %s: @nothrow function can propagate a source error", f.Name)
	}
	if err := validateReferenceEffects(f, exports); err != nil {
		return err
	}
	if err := validateKoichiroOwnershipContracts(f, exports); err != nil {
		return err
	}
	if err := validateKoichiroFrees(f, exports); err != nil {
		return err
	}
	if !f.hasParameterInvariants() {
		return nil
	}
	if f.ExportC || len(f.TypeParameters) != 0 {
		return fmt.Errorf("KIR function %s: @invariant requires a private nongeneric function", f.Name)
	}
	for _, export := range exports {
		if export.Symbol == f.Symbol {
			return fmt.Errorf("KIR function %s: @invariant requires a private function", f.Name)
		}
	}
	matched := 0
	for _, p := range f.Parameters {
		bound, exists := f.ParameterMinimums[p.Name]
		if !exists {
			continue
		}
		matched++
		if err := validateParameterMinimum(p, bound); err != nil {
			return fmt.Errorf("KIR function %s: %w", f.Name, err)
		}
	}
	if matched != len(f.ParameterMinimums) {
		return fmt.Errorf("KIR function %s: @invariant names an unknown parameter", f.Name)
	}
	return validateParameterOrders(f)
}

func validateDiscardContract(e Expression, functions map[string]Function) error {
	switch e.Op {
	case "call":
		if target := functions[e.Target]; target.MustUseResult {
			return fmt.Errorf("@must_use result of %s cannot be discarded", target.Name)
		}
	case "select":
		if len(e.Arguments) == 3 {
			for _, arm := range e.Arguments[1:] {
				if err := validateDiscardContract(arm, functions); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func writeCPPFunctionContracts(out *strings.Builder, f Function) {
	if f.MustUseResult {
		out.WriteString("// @must_use\n")
	}
	for i, p := range f.Parameters {
		if effect, ok := f.ReferenceEffects[p.Name]; ok {
			fmt.Fprintf(out, "// @%s(p%d)\n", effect, i)
		}
		if minimum, ok := f.ParameterMinimums[p.Name]; ok {
			fmt.Fprintf(out, "// @invariant(p%d >= %s)\n", i, minimum)
		}
	}
	if len(f.ParameterOrders) != 0 {
		indices := parameterIndices(f)
		for i, p := range f.Parameters {
			if order, ok := f.ParameterOrders[p.Name]; ok {
				comparison := "<="
				if order.Strict {
					comparison = "<"
				}
				fmt.Fprintf(out, "// @invariant(p%d %s p%d)\n", i, comparison, indices[order.Upper])
			}
		}
	}
}
