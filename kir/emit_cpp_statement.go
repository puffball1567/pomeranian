package kir

import (
	"fmt"
	"strings"
)

func emitCPPStatements(function Function, statements []Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int, foreignEffects map[string]bool, proof cppContractProof) (string, error) {
	var output strings.Builder
	padding := strings.Repeat("  ", indent)
	projectionMoves := cppProjectionMoves(statements)
	reads := cppContractReads(bindings, bindingTypes, proof.writes)
	for statementIndex, statement := range statements {
		switch statement.Op {
		case "defer":
			code, err := emitCPPDeferredCall(statement, reads, functions, localIndex, indent, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "throw":
			value, err := emitCPPExpressionWithEffects(*statement.Value, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "throw kir_source_error{" + value + "};\n")
		case "try":
			code, err := emitCPPTry(function, statement, bindings, bindingTypes, functions, localIndex, indent, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "trap":
			if statement.KenbiGotoNoreturn {
				output.WriteString(emitCPPKenbiTerminal(function.Symbol, localIndex, padding))
			} else {
				output.WriteString(padding + "kir_trap();\n")
			}
		case "value-set", "value-update":
			code, err := emitCPPValueWrite(statement, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + code + "\n")
		case "record-set":
			path, typ, _ := recordPath(statement.Type, statement.Fields)
			value, err := emitCPPExpressionWithEffects(*statement.Value, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			if isOwnedRecord(statement.Type) && (isOwnedScalar(typ) || isOwnedArray(typ)) {
				output.WriteString(padding + emitCPPOwnedFieldReplacement(bindings[statement.Name]+path, typ, *statement.Value, value) + "\n")
				continue
			}
			output.WriteString(padding + bindings[statement.Name] + path + " = " + cppCoerce(typ, statement.Value.Type, value) + ";\n")
		case "array-update":
			code, err := emitCPPArrayUpdate(statement, reads, functions, foreignEffects, padding)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "array-set":
			code, err := emitCPPArraySet(statement, reads, functions, foreignEffects, padding)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "switch":
			code, err := emitCPPSwitch(function, statement, bindings, bindingTypes, functions, localIndex, indent, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			output.WriteString(code)
		case "break", "continue":
			output.WriteString(padding + statement.Op + ";\n")
		case "while":
			condition, err := emitCPPExpressionWithEffects(proof.guard(*statement.Condition), reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			body, err := emitCPPStatements(function, statement.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			condition = cppControlCondition(*statement.Condition, condition)
			if statement.KenbiGotoBackward {
				output.WriteString(cppKenbiBackwardLoop(padding, condition, body))
			} else {
				output.WriteString(padding + "while (" + condition + ") {\n" + body + padding + "}\n")
			}
		case "discard":
			if statement.KenbiGotoNoreturn {
				condition, err := emitCPPExpressionWithEffects(statement.Value.Arguments[0], reads, functions, foreignEffects)
				if err != nil {
					return "", err
				}
				output.WriteString(padding + "if (!(" + condition + ")) {\n")
				output.WriteString(emitCPPKenbiTerminal(function.Symbol, localIndex, padding+"  "))
				output.WriteString(padding + "}\n")
				continue
			}
			value, err := emitCPPStatementValue(statement, *statement.Value, reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "(void)(" + value + ");\n")
		case "block":
			body, err := emitCPPStatements(function, statement.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			output.WriteString(padding + "{\n" + body + padding + "}\n")
		case "declare":
			name := fmt.Sprintf("l%d", *localIndex)
			*localIndex++
			bindings[statement.Name] = name
			bindingTypes[statement.Name] = statement.Type
			reads[statement.Name] = cppContractRead(name, statement.Type, proof.writes[statement.Name])
			value := cppType(statement.Type) + "(0)"
			if isArray(statement.Type) || isRecord(statement.Type) {
				value = cppType(statement.Type) + "{}"
			}
			if statement.Value != nil {
				initializer := *statement.Value
				if statement.KenbiCopy {
					initializer = initializer.Arguments[0].Arguments[0]
				}
				if statement.KenbiMem || statement.KenbiAllocator || statement.KenbiEscapes {
					initializer = initializer.Arguments[0]
				}
				generated, err := emitCPPStatementValue(statement, initializer, reads, functions, foreignEffects)
				if err != nil {
					return "", err
				}
				if statement.KenbiCopy {
					generated = "(" + generated + ").kir_checked_box_copy()"
				}
				if statement.KenbiMem || statement.KenbiAllocator || statement.KenbiEscapes {
					element, _ := ownedScalarElement(statement.Type)
					payload := cppCoerce(element, initializer.Type, generated)
					factory := cppType(statement.Type) + "::kir_checked_box_allocate"
					switch {
					case statement.KenbiAllocator:
						factory = cppType(statement.Type) + "::kir_checked_box_family"
					case statement.KenbiEscapes:
						factory = "kir_box_from_escape_" + boxAdoptionID(element)
					}
					generated = factory + "(" + payload + ")"
				}
				if projectionMoves[statementIndex] {
					generated = "std::move(" + generated + ")"
				}
				value = cppCoerce(statement.Type, statement.Value.Type, generated)
				if isMoveOnly(statement.Type) && statement.Value.Op == "variable" {
					value = "std::move(" + value + ")"
				}
			}
			// Source bindings (including destructured loop elements) may be
			// intentionally unused. Preserve initialization and RAII lifetime;
			// make that intent explicit, as for generated function parameters.
			if len(statement.KenbiCalls) != 0 {
				output.WriteString(padding + cppCallTargetsComment(statement.KenbiCalls) + "\n")
			}
			output.WriteString(padding + "[[maybe_unused]] " + cppType(statement.Type) + " " + name + " = " + value + ";")
			if statement.KenbiMove {
				output.WriteString(" // @move")
			}
			output.WriteByte('\n')
		case "assign":
			if bindingTypes[statement.Name] == TypeString && cppStringAppendAssignment(statement, function) {
				value, err := emitCPPExpressionWithEffects(statement.Value.Arguments[1], reads, functions, foreignEffects)
				if err != nil {
					return "", err
				}
				output.WriteString(padding + bindings[statement.Name] + ".append(" + value + ");\n")
				continue
			}
			valueBindings := cppDynamicAssignmentBindings(statement, function, reads)
			valueBindings = cppMapAssignmentBindings(statement, function, valueBindings)
			valueBindings = cppCheckedAssignmentBindings(statement, function, valueBindings)
			value, err := emitCPPExpressionWithEffects(*statement.Value, valueBindings, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			if isMoveOnly(statement.Type) && statement.Value.Op == "variable" {
				value = "std::move(" + value + ")"
			}
			output.WriteString(padding + bindings[statement.Name] + " = " + cppCoerce(bindingTypes[statement.Name], statement.Value.Type, value) + ";")
			if statement.MaintainsInvariant {
				output.WriteString(" // @maintains")
			}
			if statement.KenbiMove {
				output.WriteString(" // @move")
			}
			output.WriteByte('\n')
		case "if":
			condition, err := emitCPPExpressionWithEffects(proof.guard(*statement.Condition), reads, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			condition = cppControlCondition(*statement.Condition, condition)
			output.WriteString(padding + "if (" + condition + ") {\n")
			thenBody, err := emitCPPStatements(function, statement.Then, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof)
			if err != nil {
				return "", err
			}
			output.WriteString(thenBody)
			output.WriteString(padding + "}")
			if len(statement.Else) != 0 {
				output.WriteString(" else {\n")
				elseBody, err := emitCPPStatements(function, statement.Else, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1, foreignEffects, proof)
				if err != nil {
					return "", err
				}
				output.WriteString(elseBody)
				output.WriteString(padding + "}")
			}
			output.WriteByte('\n')
		case "return":
			if statement.Value == nil {
				output.WriteString(padding + "return;\n")
				continue
			}
			returnBindings := cppReturnValueBindings(*statement.Value, function, reads)
			value, err := emitCPPExpressionWithEffects(*statement.Value, returnBindings, functions, foreignEffects)
			if err != nil {
				return "", err
			}
			value = cppCoerce(function.Result, statement.Value.Type, value)
			if function.KenbiOwnsResult && statement.Value.Op != "variable" {
				// Kenbi tracks the named RAII result through the return.
				name := fmt.Sprintf("kir_owned_result_%d", *localIndex)
				*localIndex++
				output.WriteString(padding + cppType(function.Result) + " " + name + " = " + value + ";\n")
				value = name
			}
			output.WriteString(padding + "return " + value + ";\n")
		}
	}
	return output.String(), nil
}
