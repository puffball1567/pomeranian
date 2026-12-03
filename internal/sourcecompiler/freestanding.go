package sourcecompiler

import (
	"fmt"
	"go-to-nim/kir"
)

// This is a deliberately narrow source profile. The native build must still
// audit its object symbols and target runtime requirements.
type freestandingLimits struct {
	arrayElements uint64
	recordFields  uint64
}

func validateFreestandingCore(module kir.Module, limits freestandingLimits) error {
	if module.Memory != "" || module.Library || len(module.Intrinsics) != 0 {
		return fmt.Errorf("freestanding source requires nonallocating executable core")
	}
	for _, function := range module.Functions {
		if function.ForeignCPP != nil || len(function.TypeParameters) != 0 || !freestandingValue(function.Result, true, limits) {
			return fmt.Errorf("freestanding function %s requires a bounded value signature without foreign bindings or generics", function.Name)
		}
		for _, parameter := range function.Parameters {
			if !freestandingValue(parameter.Type, false, limits) {
				return fmt.Errorf("freestanding function %s has unsupported parameter %s", function.Name, parameter.Name)
			}
		}
		if err := freestandingStatements(function.Body, limits); err != nil {
			return fmt.Errorf("freestanding function %s: %w", function.Name, err)
		}
	}
	return nil
}

func freestandingScalar(typ kir.Type, result bool) bool {
	switch typ {
	case kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64,
		kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64:
		return true
	case kir.TypeVoid:
		return result
	}
	return false
}

func freestandingValue(typ kir.Type, result bool, limits freestandingLimits) bool {
	if freestandingScalar(typ, result) {
		return true
	}
	if _, _, ok := kir.ArrayInfo(typ); ok {
		leaf, _, ok := freestandingArrayShape(typ, limits)
		if !ok {
			return false
		}
		return freestandingScalar(leaf, false) || freestandingRecordValid(leaf, limits)
	}
	return freestandingRecordValid(typ, limits)
}

// Each contiguous array chain has its own flattened slot cap. Entering a
// record resets the chain; the record cap separately bounds its scalar leaves.
func freestandingArrayShape(typ kir.Type, limits freestandingLimits) (kir.Type, uint64, bool) {
	if limits.arrayElements == 0 {
		return "", 0, false
	}
	slots := uint64(1)
	for {
		length, element, ok := kir.ArrayInfo(typ)
		if !ok {
			return typ, slots, true
		}
		if length != 0 && slots > limits.arrayElements/length {
			return "", 0, false
		}
		slots *= length
		typ = element
	}
}

func freestandingRecordValid(typ kir.Type, limits freestandingLimits) bool {
	if limits.recordFields == 0 {
		return false
	}
	_, ok := freestandingRecordLeaves(typ, limits, limits.recordFields)
	return ok
}

func freestandingRecordLeaves(typ kir.Type, limits freestandingLimits, budget uint64) (uint64, bool) {
	if freestandingScalar(typ, false) {
		return 1, budget >= 1
	}
	if _, _, ok := kir.ArrayInfo(typ); ok {
		leaf, slots, ok := freestandingArrayShape(typ, limits)
		if !ok {
			return 0, false
		}
		if slots == 0 {
			_, ok := freestandingRecordLeaves(leaf, limits, limits.recordFields)
			return 0, ok
		}
		count, ok := freestandingRecordLeaves(leaf, limits, budget/slots)
		return slots * count, ok
	}
	fields, ok := kir.RecordInfo(typ)
	if !ok || limits.recordFields == 0 {
		return 0, false
	}
	var total uint64
	for _, field := range fields {
		count, ok := freestandingRecordLeaves(field.Type, limits, budget-total)
		if !ok {
			return 0, false
		}
		total += count
	}
	return total, true
}

func freestandingExpression(expr kir.Expression, limits freestandingLimits) error {
	if !freestandingValue(expr.Type, false, limits) {
		return fmt.Errorf("expression type %s is outside the freestanding core", expr.Type)
	}
	if len(expr.Fields) != 0 && expr.Op != "record-new" {
		return fmt.Errorf("record field expressions are outside the freestanding core")
	}
	switch expr.Op {
	case "constant", "variable", "unary", "binary", "convert", "call", "select", "minmax",
		"bit-count", "bit-transform", "bit-shape", "checked-add", "checked-sub", "checked-mul",
		"saturating-add", "saturating-sub", "saturating-mul", "runtime-assert",
		"integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs",
		"integer-convert-checked", "integer-convert-saturating",
		"integer-midpoint", "integer-try-gcd", "integer-try-lcm",
		"integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned",
		"layout-size", "layout-align", "layout-offset", "static-assert", "bit-cast",
		"bytes-encode-le", "bytes-encode-be", "bytes-decode-le", "bytes-decode-be",
		"array-new", "array-index", "array-len", "array-repeat", "array-slice", "array-flat",
		"array-index-of", "array-last-index-of", "array-includes-value",
		"array-splice", "array-fill-range", "array-copy-within",
		"array-read", "array-write", "sequence-at", "sequence-at-or", "sequence-read-or", "sequence-with",
		"record-new", "record-field", "tuple-concat", "tuple-length", "tuple-to-array", "tuple-slice", "tuple-reversed", "tuple-with":
	default:
		return fmt.Errorf("expression operation %s is outside the freestanding core", expr.Op)
	}
	if expr.Intrinsic != "" {
		return fmt.Errorf("intrinsic and generic expressions are outside the freestanding core")
	}
	if expr.Op == "layout-size" || expr.Op == "layout-align" || expr.Op == "layout-offset" {
		if len(expr.TypeArguments) != 1 || !freestandingValue(expr.TypeArguments[0], false, limits) {
			return fmt.Errorf("layout query type is outside the freestanding core")
		}
	} else if len(expr.TypeArguments) != 0 {
		return fmt.Errorf("generic expressions are outside the freestanding core")
	}
	for _, argument := range expr.Arguments {
		if err := freestandingExpression(argument, limits); err != nil {
			return err
		}
	}
	return nil
}

func freestandingStatements(statements []kir.Statement, limits freestandingLimits) error {
	for _, statement := range statements {
		arrayWrite := statement.Op == "array-set" || statement.Op == "array-update"
		if len(statement.Fields) != 0 && statement.Op != "record-set" || len(statement.Indices) != 0 && !arrayWrite || len(statement.Cases) != 0 && statement.Op != "switch" || statement.Index != nil && !arrayWrite {
			return fmt.Errorf("aggregate or switch statement metadata is outside the freestanding core")
		}
		for _, index := range statement.Indices {
			if err := freestandingExpression(index, limits); err != nil {
				return err
			}
		}
		if len(statement.Path) != 0 {
			if statement.Op != "value-set" && statement.Op != "value-update" {
				return fmt.Errorf("aggregate path operation is outside the freestanding core")
			}
			for _, step := range statement.Path {
				if step.Index != nil {
					if err := freestandingExpression(*step.Index, limits); err != nil {
						return err
					}
				}
			}
		}
		switch statement.Op {
		case "declare", "assign", "return", "discard", "if", "while", "block", "break", "continue", "trap", "switch", "array-set", "array-update", "record-set", "value-set", "value-update":
		default:
			return fmt.Errorf("statement operation %s is outside the freestanding core", statement.Op)
		}
		if statement.Type != "" && !freestandingValue(statement.Type, false, limits) {
			return fmt.Errorf("statement type %s is outside the freestanding core", statement.Type)
		}
		for _, expression := range []*kir.Expression{statement.Value, statement.Condition} {
			if expression != nil {
				if err := freestandingExpression(*expression, limits); err != nil {
					return err
				}
			}
		}
		if statement.Index != nil {
			if err := freestandingExpression(*statement.Index, limits); err != nil {
				return err
			}
		}
		for _, nested := range [][]kir.Statement{statement.Then, statement.Else, statement.Body} {
			if err := freestandingStatements(nested, limits); err != nil {
				return err
			}
		}
		for _, entry := range statement.Cases {
			for _, value := range entry.Values {
				if err := freestandingExpression(value, limits); err != nil {
					return err
				}
			}
			if err := freestandingStatements(entry.Body, limits); err != nil {
				return err
			}
		}
	}
	return nil
}
