package compiler

import (
	"encoding/json"
	"fmt"
	"strings"
)

// emitFreestandingDirectC consumes the serialized IR artifact rather than the
// Go AST. F2b intentionally accepts only bool/fixed-width scalar functions
// whose body is either a single return expression or a scalar statement
// sequence of local declarations, single-target assignments, conditionals,
// and a final return.
func emitFreestandingDirectC(encodedIR []byte) ([]byte, error) {
	var module FreestandingIRModule
	if err := json.Unmarshal(encodedIR, &module); err != nil {
		return nil, fmt.Errorf("decode freestanding IR for direct C: %w", err)
	}
	if module.Version != freestandingIRVersion {
		return nil, fmt.Errorf("direct C requires freestanding IR version %d", freestandingIRVersion)
	}
	functions := make(map[string]FreestandingIRFunction, len(module.Functions))
	for _, function := range module.Functions {
		functions[function.Symbol] = function
		hasExpression := function.ReturnExpression != nil
		hasBody := len(function.Body) != 0
		if len(function.Results) != 1 || hasExpression == hasBody {
			return nil, fmt.Errorf("direct C function %s must contain exactly one executable single-return expression or scalar statement body", function.GoName)
		}
		if _, err := directCSignatureType(function.Results[0].Type); err != nil {
			return nil, fmt.Errorf("direct C function %s result: %w", function.GoName, err)
		}
		for _, parameter := range function.Parameters {
			if _, err := directCSignatureType(parameter.Type); err != nil {
				return nil, fmt.Errorf("direct C function %s parameter %s: %w", function.GoName, parameter.Name, err)
			}
		}
	}
	entry, ok := functions[module.EntrySymbol]
	if !ok {
		return nil, fmt.Errorf("direct C entry symbol %s is absent from freestanding IR", module.EntrySymbol)
	}
	if len(entry.Parameters) != 0 {
		return nil, fmt.Errorf("direct C entry %s must not have parameters", entry.GoName)
	}

	var output strings.Builder
	output.WriteString("/* Generated from freestanding-ir.json. DO NOT EDIT. */\n")
	output.WriteString("#include <limits.h>\n#include <stdbool.h>\n#include <stdint.h>\n\n")
	output.WriteString("_Static_assert(CHAR_BIT == 8, \"direct C requires 8-bit bytes\");\n\n")
	signedWidths := directCModuleSignedWidths(module)
	for _, width := range []int{8, 16, 32, 64} {
		if signedWidths[width] {
			output.WriteString(directCSignedBitHelper(width))
		}
	}
	if directCModuleUsesDivision(module) {
		output.WriteString(directCDivisionHelpers)
	}
	if directCModuleUsesShift(module) {
		output.WriteString(directCShiftHelpers)
	}
	for _, function := range module.Functions {
		header, err := directCFunctionHeader(function, module.EntrySymbol)
		if err != nil {
			return nil, err
		}
		output.WriteString(header)
		output.WriteString(";\n")
	}
	output.WriteByte('\n')
	for _, function := range module.Functions {
		header, err := directCFunctionHeader(function, module.EntrySymbol)
		if err != nil {
			return nil, err
		}
		bindings := make(map[string]string, len(function.Parameters))
		bindingTypes := make(map[string]string, len(function.Parameters))
		for index, parameter := range function.Parameters {
			if parameter.Name != "" {
				bindings[parameter.Name] = fmt.Sprintf("p%d", index)
				bindingTypes[parameter.Name] = parameter.Type
			}
		}
		body, err := directCFunctionBody(function, bindings, bindingTypes, functions)
		if err != nil {
			return nil, fmt.Errorf("direct C function %s: %w", function.GoName, err)
		}
		output.WriteString(header)
		output.WriteString(" {\n")
		output.WriteString(body)
		output.WriteString("}\n\n")
	}
	return []byte(output.String()), nil
}

func directCFunctionBody(function FreestandingIRFunction, bindings, bindingTypes map[string]string, functions map[string]FreestandingIRFunction) (string, error) {
	if function.ReturnExpression != nil {
		expression, err := directCExpression(*function.ReturnExpression, bindings, functions)
		if err != nil {
			return "", err
		}
		expression, err = directCCoerceExpression(function.Results[0].Type, expression, function.ReturnExpression.Type)
		if err != nil {
			return "", fmt.Errorf("result: %w", err)
		}
		return "  return " + expression + ";\n", nil
	}

	localIndex := 0
	body, returned, err := directCStatementList(function, function.Body, bindings, bindingTypes, functions, &localIndex, true)
	if err != nil {
		return "", err
	}
	if !returned {
		return "", fmt.Errorf("scalar statement body lacks a final return")
	}
	return body, nil
}

func directCStatementList(function FreestandingIRFunction, statements []FreestandingIRStatement, bindings, bindingTypes map[string]string, functions map[string]FreestandingIRFunction, localIndex *int, requireFinalReturn bool) (string, bool, error) {
	var output strings.Builder
	returned := false
	for index, statement := range statements {
		if statement.Code != "block" && len(statement.Body) != 0 {
			return "", false, fmt.Errorf("statement %d has a lexical body on a non-block operation", index)
		}
		if returned {
			return "", false, fmt.Errorf("statement %d follows return", index)
		}
		switch statement.Code {
		case "declare":
			if statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return "", false, fmt.Errorf("statement %d declaration contains control-flow fields", index)
			}
			if statement.Name == "" || statement.Type == "" {
				return "", false, fmt.Errorf("statement %d declaration lacks name or type", index)
			}
			if _, exists := bindings[statement.Name]; exists {
				return "", false, fmt.Errorf("statement %d redeclares %s", index, statement.Name)
			}
			ctype, err := directCSignatureType(statement.Type)
			if err != nil {
				return "", false, fmt.Errorf("statement %d declaration %s: %w", index, statement.Name, err)
			}
			value := "((" + ctype + ")0)"
			if statement.Expression != nil {
				value, err = directCExpression(*statement.Expression, bindings, functions)
				if err != nil {
					return "", false, fmt.Errorf("statement %d declaration %s: %w", index, statement.Name, err)
				}
				value, err = directCCoerceExpression(statement.Type, value, statement.Expression.Type)
				if err != nil {
					return "", false, fmt.Errorf("statement %d declaration %s: %w", index, statement.Name, err)
				}
			}
			cname := fmt.Sprintf("l%d", *localIndex)
			*localIndex = *localIndex + 1
			bindings[statement.Name] = cname
			bindingTypes[statement.Name] = statement.Type
			fmt.Fprintf(&output, "  %s %s = %s;\n", ctype, cname, value)
		case "assign":
			if statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return "", false, fmt.Errorf("statement %d assignment contains control-flow fields", index)
			}
			cname, exists := bindings[statement.Name]
			targetType, typed := bindingTypes[statement.Name]
			if statement.Name == "" || !exists || !typed || statement.Expression == nil {
				return "", false, fmt.Errorf("statement %d assignment target %s is unresolved", index, statement.Name)
			}
			if statement.Type == "" || statement.Type != targetType {
				return "", false, fmt.Errorf("statement %d assignment %s type %s does not match target type %s", index, statement.Name, statement.Type, targetType)
			}
			value, err := directCExpression(*statement.Expression, bindings, functions)
			if err != nil {
				return "", false, fmt.Errorf("statement %d assignment %s: %w", index, statement.Name, err)
			}
			value, err = directCCoerceExpression(targetType, value, statement.Expression.Type)
			if err != nil {
				return "", false, fmt.Errorf("statement %d assignment %s: %w", index, statement.Name, err)
			}
			output.WriteString("  " + cname + " = " + value + ";\n")
		case "if":
			if statement.Name != "" || statement.Type != "" || statement.Expression != nil {
				return "", false, fmt.Errorf("statement %d if contains scalar statement fields", index)
			}
			if statement.Condition == nil || !directCBooleanType(statement.Condition.Type) {
				return "", false, fmt.Errorf("statement %d if condition must be boolean", index)
			}
			condition, err := directCExpression(*statement.Condition, bindings, functions)
			if err != nil {
				return "", false, fmt.Errorf("statement %d if condition: %w", index, err)
			}
			thenBody, thenReturned, err := directCStatementList(
				function, statement.Then, directCCopyBindings(bindings), directCCopyBindings(bindingTypes), functions, localIndex, false,
			)
			if err != nil {
				return "", false, fmt.Errorf("statement %d if branch: %w", index, err)
			}
			if thenReturned {
				return "", false, fmt.Errorf("statement %d if branch return is unsupported", index)
			}
			output.WriteString("  if ((" + condition + ") != 0) {\n")
			output.WriteString(directCIndentStatements(thenBody))
			output.WriteString("  }")
			if len(statement.Else) != 0 {
				elseBody, elseReturned, err := directCStatementList(
					function, statement.Else, directCCopyBindings(bindings), directCCopyBindings(bindingTypes), functions, localIndex, false,
				)
				if err != nil {
					return "", false, fmt.Errorf("statement %d else branch: %w", index, err)
				}
				if elseReturned {
					return "", false, fmt.Errorf("statement %d else branch return is unsupported", index)
				}
				output.WriteString(" else {\n")
				output.WriteString(directCIndentStatements(elseBody))
				output.WriteString("  }")
			}
			output.WriteByte('\n')
		case "return":
			if statement.Name != "" || statement.Type != "" || statement.Condition != nil || len(statement.Then) != 0 || len(statement.Else) != 0 {
				return "", false, fmt.Errorf("statement %d return contains non-return fields", index)
			}
			if !requireFinalReturn || statement.Expression == nil || index != len(statements)-1 {
				return "", false, fmt.Errorf("statement %d return must be the function's final statement and contain one expression", index)
			}
			value, err := directCExpression(*statement.Expression, bindings, functions)
			if err != nil {
				return "", false, fmt.Errorf("statement %d return: %w", index, err)
			}
			value, err = directCCoerceExpression(function.Results[0].Type, value, statement.Expression.Type)
			if err != nil {
				return "", false, fmt.Errorf("statement %d result: %w", index, err)
			}
			output.WriteString("  return " + value + ";\n")
			returned = true
		default:
			return "", false, fmt.Errorf("statement %d code %s is unsupported", index, statement.Code)
		}
	}
	if requireFinalReturn && !returned {
		return "", false, fmt.Errorf("scalar statement body lacks a final return")
	}
	return output.String(), returned, nil
}

func directCCopyBindings(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for name, value := range source {
		result[name] = value
	}
	return result
}

func directCIndentStatements(source string) string {
	if source == "" {
		return ""
	}
	trimmed := strings.TrimSuffix(source, "\n")
	return "  " + strings.ReplaceAll(trimmed, "\n", "\n  ") + "\n"
}

func directCFunctionHeader(function FreestandingIRFunction, entrySymbol string) (string, error) {
	result, err := directCSignatureType(function.Results[0].Type)
	if err != nil {
		return "", err
	}
	prefix := "static "
	if function.Symbol == entrySymbol {
		prefix = ""
	}
	parameters := make([]string, 0, len(function.Parameters))
	for index, parameter := range function.Parameters {
		typ, err := directCSignatureType(parameter.Type)
		if err != nil {
			return "", err
		}
		parameters = append(parameters, fmt.Sprintf("%s p%d", typ, index))
	}
	if len(parameters) == 0 {
		parameters = append(parameters, "void")
	}
	return fmt.Sprintf("%s%s %s(%s)", prefix, result, function.Symbol, strings.Join(parameters, ", ")), nil
}

func directCSignatureType(typeID string) (string, error) {
	underlying := directCUnderlyingTypeID(typeID)
	switch underlying {
	case "bool":
		return "uint8_t", nil
	case "i8":
		return "int8_t", nil
	case "i16":
		return "int16_t", nil
	case "i32":
		return "int32_t", nil
	case "i64":
		return "int64_t", nil
	case "u8":
		return "uint8_t", nil
	case "u16":
		return "uint16_t", nil
	case "u32":
		return "uint32_t", nil
	case "u64":
		return "uint64_t", nil
	default:
		return "", fmt.Errorf("type %s is outside the F2b bool/fixed-width-scalar subset", typeID)
	}
}

func directCUnderlyingTypeID(typeID string) string {
	for strings.HasPrefix(typeID, "named:") && strings.HasSuffix(typeID, ">") {
		opening := strings.IndexByte(typeID, '<')
		if opening < 0 {
			break
		}
		typeID = typeID[opening+1 : len(typeID)-1]
	}
	return typeID
}

func directCExpression(expression FreestandingIRExpression, parameters map[string]string, functions map[string]FreestandingIRFunction) (string, error) {
	underlying := directCUnderlyingTypeID(expression.Type)
	switch underlying {
	case "bool", "const-bool", "i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64", "const-int":
	default:
		return "", fmt.Errorf("expression type %s is outside the F2b bool/fixed-width-scalar subset", expression.Type)
	}
	switch expression.Code {
	case "constant":
		if directCBooleanType(expression.Type) {
			switch expression.Value {
			case "true":
				return "UINT8_C(1)", nil
			case "false":
				return "UINT8_C(0)", nil
			default:
				return "", fmt.Errorf("boolean constant %s is invalid", expression.Value)
			}
		}
		return "UINT64_C(" + expression.Value + ")", nil
	case "variable":
		name, ok := parameters[expression.Name]
		if !ok {
			return "", fmt.Errorf("variable %s is not in scope", expression.Name)
		}
		return name, nil
	case "convert":
		if len(expression.Arguments) != 1 {
			return "", fmt.Errorf("conversion has %d arguments", len(expression.Arguments))
		}
		argument, err := directCExpression(expression.Arguments[0], parameters, functions)
		if err != nil {
			return "", err
		}
		return directCCoerceExpression(expression.Target, argument, expression.Arguments[0].Type)
	case "call":
		function, ok := functions[expression.Target]
		if !ok {
			return "", fmt.Errorf("call target %s is absent", expression.Target)
		}
		if len(expression.Arguments) != len(function.Parameters) {
			return "", fmt.Errorf("call target %s expects %d arguments, got %d", expression.Target, len(function.Parameters), len(expression.Arguments))
		}
		arguments := make([]string, 0, len(expression.Arguments))
		for index, argument := range expression.Arguments {
			value, err := directCExpression(argument, parameters, functions)
			if err != nil {
				return "", err
			}
			value, err = directCCoerceExpression(function.Parameters[index].Type, value, argument.Type)
			if err != nil {
				return "", err
			}
			arguments = append(arguments, value)
		}
		return expression.Target + "(" + strings.Join(arguments, ", ") + ")", nil
	case "unary":
		if len(expression.Arguments) != 1 {
			return "", fmt.Errorf("unary %s has %d arguments", expression.Operator, len(expression.Arguments))
		}
		if expression.Operator == "!" {
			if !directCBooleanType(expression.Type) || !directCBooleanType(expression.Arguments[0].Type) {
				return "", fmt.Errorf("logical not requires a boolean operand")
			}
			argument, err := directCExpression(expression.Arguments[0], parameters, functions)
			if err != nil {
				return "", err
			}
			return directCCastExpression(expression.Type, "(!("+argument+"))")
		}
		if !directCIntegerType(expression.Type) || !directCIntegerType(expression.Arguments[0].Type) {
			return "", fmt.Errorf("unary operator %s requires an integer operand", expression.Operator)
		}
		operator := expression.Operator
		if operator == "^" {
			operator = "~"
		}
		if operator != "+" && operator != "-" && operator != "~" {
			return "", fmt.Errorf("unary operator %s is unsupported", expression.Operator)
		}
		argument, err := directCExpression(expression.Arguments[0], parameters, functions)
		if err != nil {
			return "", err
		}
		bits, err := directCNumericBits(argument, expression.Arguments[0].Type)
		if err != nil {
			return "", err
		}
		return directCCastExpression(expression.Type, "("+operator+"((uint64_t)("+bits+")))")
	case "binary":
		if len(expression.Arguments) != 2 {
			return "", fmt.Errorf("binary %s has %d arguments", expression.Operator, len(expression.Arguments))
		}
		left, err := directCExpression(expression.Arguments[0], parameters, functions)
		if err != nil {
			return "", err
		}
		right, err := directCExpression(expression.Arguments[1], parameters, functions)
		if err != nil {
			return "", err
		}
		leftType := expression.Arguments[0].Type
		rightType := expression.Arguments[1].Type
		switch expression.Operator {
		case "&&", "||":
			if !directCBooleanType(expression.Type) || !directCBooleanType(leftType) || !directCBooleanType(rightType) {
				return "", fmt.Errorf("logical operator %s requires boolean operands and result", expression.Operator)
			}
			return directCCastExpression(expression.Type, "(("+left+") "+expression.Operator+" ("+right+"))")
		case "==", "!=":
			if !directCBooleanType(expression.Type) {
				return "", fmt.Errorf("comparison %s requires a boolean result", expression.Operator)
			}
			left, right, cast, err := directCComparisonOperands(left, leftType, right, rightType)
			if err != nil {
				return "", fmt.Errorf("comparison %s: %w", expression.Operator, err)
			}
			return directCCastExpression(expression.Type, "(("+cast+")("+left+") "+expression.Operator+" ("+cast+")("+right+"))")
		case "<", "<=", ">", ">=":
			if !directCBooleanType(expression.Type) {
				return "", fmt.Errorf("ordered comparison %s requires a boolean result", expression.Operator)
			}
			left, right, cast, err := directCComparisonOperands(left, leftType, right, rightType)
			if err != nil || cast == "uint8_t" {
				return "", fmt.Errorf("ordered comparison %s requires compatible integer operands", expression.Operator)
			}
			return directCCastExpression(expression.Type, "(("+cast+")("+left+") "+expression.Operator+" ("+cast+")("+right+"))")
		case "/", "%":
			return directCDivisionExpression(expression.Type, expression.Operator, left, leftType, right, rightType)
		case "<<", ">>":
			return directCShiftExpression(expression.Type, expression.Operator, left, leftType, right, rightType)
		case "+", "-", "*", "&", "|", "^":
			if !directCIntegerType(expression.Type) || !directCIntegerType(leftType) || !directCIntegerType(rightType) {
				return "", fmt.Errorf("binary operator %s requires integer operands and result", expression.Operator)
			}
		default:
			return "", fmt.Errorf("binary operator %s is unsupported", expression.Operator)
		}
		leftBits, err := directCNumericBits(left, leftType)
		if err != nil {
			return "", err
		}
		rightBits, err := directCNumericBits(right, rightType)
		if err != nil {
			return "", err
		}
		value := "(((uint64_t)(" + leftBits + ")) " + expression.Operator + " ((uint64_t)(" + rightBits + ")))"
		return directCCastExpression(expression.Type, value)
	default:
		return "", fmt.Errorf("expression code %s is unsupported", expression.Code)
	}
}

func directCBooleanType(typeID string) bool {
	underlying := directCUnderlyingTypeID(typeID)
	return underlying == "bool" || underlying == "const-bool"
}

func directCNumericType(typeID string) bool {
	switch directCUnderlyingTypeID(typeID) {
	case "u8", "u16", "u32", "u64", "const-int":
		return true
	default:
		return false
	}
}

func directCSignedNumericType(typeID string) bool {
	switch directCUnderlyingTypeID(typeID) {
	case "i8", "i16", "i32", "i64":
		return true
	default:
		return false
	}
}

func directCIntegerType(typeID string) bool {
	return directCNumericType(typeID) || directCSignedNumericType(typeID)
}

func directCComparisonOperands(leftValue, leftType, rightValue, rightType string) (string, string, string, error) {
	if directCBooleanType(leftType) && directCBooleanType(rightType) {
		return leftValue, rightValue, "uint8_t", nil
	}
	leftSigned := directCSignedNumericType(leftType)
	rightSigned := directCSignedNumericType(rightType)
	leftConstant := directCUnderlyingTypeID(leftType) == "const-int"
	rightConstant := directCUnderlyingTypeID(rightType) == "const-int"
	if leftSigned || rightSigned {
		if !leftSigned && !leftConstant || !rightSigned && !rightConstant {
			return "", "", "", fmt.Errorf("cannot mix signed and unsigned typed operands %s and %s", leftType, rightType)
		}
		if leftSigned && rightSigned && directCIntegerWidth(leftType) != directCIntegerWidth(rightType) {
			return "", "", "", fmt.Errorf("signed operand widths differ: %s and %s", leftType, rightType)
		}
		var err error
		if leftConstant {
			leftValue, err = directCCoerceExpression(rightType, leftValue, leftType)
		} else if rightConstant {
			rightValue, err = directCCoerceExpression(leftType, rightValue, rightType)
		}
		if err != nil {
			return "", "", "", err
		}
		return leftValue, rightValue, "int64_t", nil
	}
	if !directCNumericType(leftType) || !directCNumericType(rightType) {
		return "", "", "", fmt.Errorf("operands %s and %s are not comparable scalars", leftType, rightType)
	}
	if !leftConstant && !rightConstant && directCIntegerWidth(leftType) != directCIntegerWidth(rightType) {
		return "", "", "", fmt.Errorf("unsigned operand widths differ: %s and %s", leftType, rightType)
	}
	return leftValue, rightValue, "uint64_t", nil
}

func directCIntegerWidth(typeID string) int {
	switch directCUnderlyingTypeID(typeID) {
	case "i8", "u8":
		return 8
	case "i16", "u16":
		return 16
	case "i32", "u32":
		return 32
	case "i64", "u64", "const-int":
		return 64
	default:
		return 0
	}
}

func directCDivisionExpression(resultType, operator, leftValue, leftType, rightValue, rightType string) (string, error) {
	resultUnderlying := directCUnderlyingTypeID(resultType)
	if resultUnderlying == "const-int" || !directCIntegerType(resultType) {
		return "", fmt.Errorf("binary operator %s requires a fixed-width integer result", operator)
	}
	values := []*string{&leftValue, &rightValue}
	types := []string{leftType, rightType}
	for index, operandType := range types {
		if directCUnderlyingTypeID(operandType) == "const-int" {
			coerced, err := directCCoerceExpression(resultType, *values[index], operandType)
			if err != nil {
				return "", err
			}
			*values[index] = coerced
			continue
		}
		if directCUnderlyingTypeID(operandType) != resultUnderlying {
			return "", fmt.Errorf("binary operator %s has incompatible operand types %s and %s for result %s", operator, leftType, rightType, resultType)
		}
	}
	leftBits, err := directCNumericBits(leftValue, resultType)
	if err != nil {
		return "", err
	}
	rightBits, err := directCNumericBits(rightValue, resultType)
	if err != nil {
		return "", err
	}
	helper := "go_unsigned_div_bits"
	if operator == "%" {
		helper = "go_unsigned_rem_bits"
	}
	value := ""
	if directCSignedNumericType(resultType) {
		if operator == "/" {
			helper = "go_signed_div_bits"
		} else {
			helper = "go_signed_rem_bits"
		}
		width := directCIntegerWidth(resultType)
		mask, sign := directCDivisionMaskAndSign(width)
		value = helper + "((uint64_t)(" + leftBits + "), (uint64_t)(" + rightBits + "), " + mask + ", " + sign + ")"
	} else {
		value = helper + "((uint64_t)(" + leftBits + "), (uint64_t)(" + rightBits + "))"
	}
	return directCCastExpression(resultType, value)
}

func directCDivisionMaskAndSign(width int) (string, string) {
	if width == 64 {
		return "UINT64_MAX", "(UINT64_C(1) << 63)"
	}
	mask := (uint64(1) << width) - 1
	return fmt.Sprintf("UINT64_C(%d)", mask), fmt.Sprintf("(UINT64_C(1) << %d)", width-1)
}

func directCShiftExpression(resultType, operator, leftValue, leftType, rightValue, rightType string) (string, error) {
	resultUnderlying := directCUnderlyingTypeID(resultType)
	if resultUnderlying == "const-int" || !directCIntegerType(resultType) {
		return "", fmt.Errorf("binary operator %s requires a fixed-width integer result", operator)
	}
	if directCUnderlyingTypeID(leftType) == "const-int" {
		coerced, err := directCCoerceExpression(resultType, leftValue, leftType)
		if err != nil {
			return "", err
		}
		leftValue = coerced
	} else if directCUnderlyingTypeID(leftType) != resultUnderlying {
		return "", fmt.Errorf("binary operator %s has incompatible left operand %s for result %s", operator, leftType, resultType)
	}
	if !directCIntegerType(rightType) {
		return "", fmt.Errorf("binary operator %s requires an integer shift count, got %s", operator, rightType)
	}
	leftBits, err := directCNumericBits(leftValue, resultType)
	if err != nil {
		return "", err
	}
	rightBits, err := directCNumericBits(rightValue, rightType)
	if err != nil {
		return "", err
	}
	width := directCIntegerWidth(resultType)
	mask, sign := directCDivisionMaskAndSign(width)
	countSign := "UINT64_C(0)"
	if directCSignedNumericType(rightType) {
		_, countSign = directCDivisionMaskAndSign(directCIntegerWidth(rightType))
	}
	count := "go_shift_count_bits((uint64_t)(" + rightBits + "), " + countSign + ")"
	helper := "go_shl_bits"
	if operator == ">>" {
		helper = "go_shr_bits"
	}
	value := helper + "((uint64_t)(" + leftBits + "), " + count + ", " + mask + ", " + sign + ", UINT32_C(" + fmt.Sprintf("%d", width) + "))"
	if !directCSignedNumericType(resultType) && operator == ">>" {
		value = helper + "((uint64_t)(" + leftBits + "), " + count + ", " + mask + ", UINT64_C(0), UINT32_C(" + fmt.Sprintf("%d", width) + "))"
	}
	return directCCastExpression(resultType, value)
}

func directCNumericBits(value, typeID string) (string, error) {
	var unsigned string
	switch directCUnderlyingTypeID(typeID) {
	case "i8", "u8":
		unsigned = "uint8_t"
	case "i16", "u16":
		unsigned = "uint16_t"
	case "i32", "u32":
		unsigned = "uint32_t"
	case "i64", "u64", "const-int":
		unsigned = "uint64_t"
	default:
		return "", fmt.Errorf("type %s has no integer bit representation", typeID)
	}
	return "((" + unsigned + ")(" + value + "))", nil
}

func directCCoerceExpression(targetType, value, sourceType string) (string, error) {
	if directCBooleanType(targetType) {
		if !directCBooleanType(sourceType) {
			return "", fmt.Errorf("conversion to bool from %s is unsupported", sourceType)
		}
		return "((uint8_t)((" + value + ") != 0))", nil
	}
	if !directCIntegerType(targetType) || !directCIntegerType(sourceType) {
		return "", fmt.Errorf("conversion from %s to %s is outside the scalar subset", sourceType, targetType)
	}
	return directCCastExpression(targetType, value)
}

func directCCastExpression(typeID, value string) (string, error) {
	underlying := directCUnderlyingTypeID(typeID)
	if underlying == "const-int" || underlying == "const-bool" {
		return value, nil
	}
	typ, err := directCSignatureType(typeID)
	if err != nil {
		return "", err
	}
	switch underlying {
	case "i8":
		return "go_i8_from_bits((uint8_t)(" + value + "))", nil
	case "i16":
		return "go_i16_from_bits((uint16_t)(" + value + "))", nil
	case "i32":
		return "go_i32_from_bits((uint32_t)(" + value + "))", nil
	case "i64":
		return "go_i64_from_bits((uint64_t)(" + value + "))", nil
	default:
		return "((" + typ + ")(" + value + "))", nil
	}
}

func directCModuleUsesSigned(module FreestandingIRModule) bool {
	return len(directCModuleSignedWidths(module)) != 0
}

func directCModuleSignedWidths(module FreestandingIRModule) map[int]bool {
	widths := make(map[int]bool)
	addType := func(typeID string) {
		if directCSignedNumericType(typeID) {
			widths[directCIntegerWidth(typeID)] = true
		}
	}
	var addExpression func(FreestandingIRExpression)
	addExpression = func(expression FreestandingIRExpression) {
		addType(expression.Type)
		addType(expression.Target)
		for _, argument := range expression.Arguments {
			addExpression(argument)
		}
	}
	var addStatements func([]FreestandingIRStatement)
	addStatements = func(statements []FreestandingIRStatement) {
		for _, statement := range statements {
			addType(statement.Type)
			if statement.Expression != nil {
				addExpression(*statement.Expression)
			}
			if statement.Condition != nil {
				addExpression(*statement.Condition)
			}
			addStatements(statement.Then)
			addStatements(statement.Else)
		}
	}
	for _, function := range module.Functions {
		for _, parameter := range function.Parameters {
			addType(parameter.Type)
		}
		for _, result := range function.Results {
			addType(result.Type)
		}
		if function.ReturnExpression != nil {
			addExpression(*function.ReturnExpression)
		}
		addStatements(function.Body)
	}
	return widths
}

func directCModuleUsesDivision(module FreestandingIRModule) bool {
	for _, function := range module.Functions {
		if function.ReturnExpression != nil && directCExpressionUsesDivision(*function.ReturnExpression) {
			return true
		}
		if directCStatementsUseExpression(function.Body, directCExpressionUsesDivision) {
			return true
		}
	}
	return false
}

func directCModuleUsesShift(module FreestandingIRModule) bool {
	for _, function := range module.Functions {
		if function.ReturnExpression != nil && directCExpressionUsesShift(*function.ReturnExpression) {
			return true
		}
		if directCStatementsUseExpression(function.Body, directCExpressionUsesShift) {
			return true
		}
	}
	return false
}

func directCStatementsUseExpression(statements []FreestandingIRStatement, predicate func(FreestandingIRExpression) bool) bool {
	for _, statement := range statements {
		if statement.Expression != nil && predicate(*statement.Expression) ||
			statement.Condition != nil && predicate(*statement.Condition) ||
			directCStatementsUseExpression(statement.Then, predicate) ||
			directCStatementsUseExpression(statement.Else, predicate) {
			return true
		}
	}
	return false
}

func directCExpressionUsesShift(expression FreestandingIRExpression) bool {
	if expression.Code == "binary" && (expression.Operator == "<<" || expression.Operator == ">>") {
		return true
	}
	for _, argument := range expression.Arguments {
		if directCExpressionUsesShift(argument) {
			return true
		}
	}
	return false
}

func directCExpressionUsesDivision(expression FreestandingIRExpression) bool {
	if expression.Code == "binary" && (expression.Operator == "/" || expression.Operator == "%") {
		return true
	}
	for _, argument := range expression.Arguments {
		if directCExpressionUsesDivision(argument) {
			return true
		}
	}
	return false
}

func directCExpressionUsesSigned(expression FreestandingIRExpression) bool {
	if directCSignedNumericType(expression.Type) || directCSignedNumericType(expression.Target) {
		return true
	}
	for _, argument := range expression.Arguments {
		if directCExpressionUsesSigned(argument) {
			return true
		}
	}
	return false
}

func directCSignedBitHelper(width int) string {
	switch width {
	case 8:
		return directCSigned8BitHelper
	case 16:
		return directCSigned16BitHelper
	case 32:
		return directCSigned32BitHelper
	case 64:
		return directCSigned64BitHelper
	default:
		return ""
	}
}

const directCSigned8BitHelper = `static inline int8_t go_i8_from_bits(uint8_t value) {
  return value <= INT8_MAX ? (int8_t)value : (int8_t)(-1 - (int8_t)(UINT8_MAX - value));
}

`

const directCSigned16BitHelper = `static inline int16_t go_i16_from_bits(uint16_t value) {
  return value <= INT16_MAX ? (int16_t)value : (int16_t)(-1 - (int16_t)(UINT16_MAX - value));
}

`

const directCSigned32BitHelper = `static inline int32_t go_i32_from_bits(uint32_t value) {
  return value <= INT32_MAX ? (int32_t)value : (int32_t)(-1 - (int32_t)(UINT32_MAX - value));
}

`

const directCSigned64BitHelper = `static inline int64_t go_i64_from_bits(uint64_t value) {
  return value <= INT64_MAX ? (int64_t)value : -1 - (int64_t)(UINT64_MAX - value);
}

`

const directCDivisionHelpers = `static inline void go_integer_divide_by_zero(void) {
  __builtin_trap();
}

static inline uint64_t go_unsigned_div_bits(uint64_t left, uint64_t right) {
  if (right == UINT64_C(0)) go_integer_divide_by_zero();
  return left / right;
}

static inline uint64_t go_unsigned_rem_bits(uint64_t left, uint64_t right) {
  if (right == UINT64_C(0)) go_integer_divide_by_zero();
  return left % right;
}

static inline uint64_t go_signed_magnitude(uint64_t value, uint64_t mask, uint64_t sign_bit) {
  value &= mask;
  return (value & sign_bit) == UINT64_C(0) ? value : ((~value) + UINT64_C(1)) & mask;
}

static inline uint64_t go_signed_div_bits(uint64_t left, uint64_t right, uint64_t mask, uint64_t sign_bit) {
  left &= mask;
  right &= mask;
  if (right == UINT64_C(0)) go_integer_divide_by_zero();
  uint64_t quotient = go_signed_magnitude(left, mask, sign_bit) / go_signed_magnitude(right, mask, sign_bit);
  if (((left ^ right) & sign_bit) != UINT64_C(0)) quotient = ((~quotient) + UINT64_C(1)) & mask;
  return quotient & mask;
}

static inline uint64_t go_signed_rem_bits(uint64_t left, uint64_t right, uint64_t mask, uint64_t sign_bit) {
  left &= mask;
  right &= mask;
  if (right == UINT64_C(0)) go_integer_divide_by_zero();
  uint64_t remainder = go_signed_magnitude(left, mask, sign_bit) % go_signed_magnitude(right, mask, sign_bit);
  if ((left & sign_bit) != UINT64_C(0)) remainder = ((~remainder) + UINT64_C(1)) & mask;
  return remainder & mask;
}

`

const directCShiftHelpers = `static inline void go_negative_shift_count(void) {
  __builtin_trap();
}

static inline uint64_t go_shift_count_bits(uint64_t count, uint64_t sign_bit) {
  if (sign_bit != UINT64_C(0) && (count & sign_bit) != UINT64_C(0)) go_negative_shift_count();
  return count;
}

static inline uint64_t go_shl_bits(uint64_t value, uint64_t count, uint64_t mask, uint64_t sign_bit, uint32_t width) {
  (void)sign_bit;
  value &= mask;
  if (count >= width) return UINT64_C(0);
  return (value << count) & mask;
}

static inline uint64_t go_shr_bits(uint64_t value, uint64_t count, uint64_t mask, uint64_t sign_bit, uint32_t width) {
  value &= mask;
  if (count >= width) return sign_bit != UINT64_C(0) && (value & sign_bit) != UINT64_C(0) ? mask : UINT64_C(0);
  uint64_t shifted = value >> count;
  if (sign_bit != UINT64_C(0) && (value & sign_bit) != UINT64_C(0)) shifted |= mask ^ (mask >> count);
  return shifted & mask;
}

`
