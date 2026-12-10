package kir

import (
	"fmt"
	"strings"
)

func genericFunctionValueArgument(typ Type) bool {
	if !validFunctionType(typ, nil) || synchronizedCapability(typ) || isTask(typ) || isSharedHandle(typ) || isOwnedScalar(typ) || isOwnedRecord(typ) || isScalarRef(typ) || isNativeObject(typ) || isBoundedBox(typ) {
		return false
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return genericFunctionValueArgument(element)
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return genericFunctionValueArgument(element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if !genericFunctionValueArgument(field.Type) {
				return false
			}
		}
	}
	if params, result, ok := FunctionInfo(typ); ok {
		for _, p := range params {
			if !genericFunctionValueArgument(p) {
				return false
			}
		}
		return result == TypeVoid || genericFunctionValueArgument(result)
	}
	return functionValueSlot(typ)
}

func functionReferenceSignature(function Function, e Expression, f Function) ([]Type, Type, error) {
	if len(e.TypeArguments) != len(f.TypeParameters) {
		return nil, "", fmt.Errorf("function-ref type argument count mismatch")
	}
	substitutions := map[string]Type{}
	for i, argument := range e.TypeArguments {
		if !genericFunctionReferenceArgument(function, argument) {
			return nil, "", fmt.Errorf("generic function-ref requires provably copyable type arguments in the caller's scope")
		}
		constraint := f.TypeParameters[i].Constraint
		if !satisfiesTypeParameterConstraint(function, argument, constraint) {
			return nil, "", fmt.Errorf("generic function-ref type argument %d violates %s constraint", i, constraint)
		}
		substitutions[f.TypeParameters[i].Name] = argument
	}
	params := make([]Type, len(f.Parameters))
	for i, p := range f.Parameters {
		if p.Ownership != OwnershipValue && (len(f.TypeParameters) == 0 || p.Ownership != OwnershipBorrow && p.Ownership != OwnershipConsume) {
			return nil, "", fmt.Errorf("function-ref requires a supported value ABI")
		}
		params[i] = substituteType(p.Type, substitutions)
	}
	return params, substituteType(f.Result, substitutions), nil
}

// A capture-free value-ABI thunk owns each argument snapshot. Any generic
// read borrow refers only to that invocation's snapshot, never to its caller.
func emitCPPGenericFunctionReference(e Expression, f Function) string {
	params, result, _ := FunctionInfo(e.Type)
	declarations := make([]string, len(params))
	arguments := make([]string, len(params))
	for i, p := range params {
		name := fmt.Sprintf("kir_value%d", i)
		declarations[i] = cppType(p) + " " + name
		arguments[i] = name
		if f.Parameters[i].Ownership != OwnershipBorrow {
			arguments[i] = "std::move(" + name + ")"
		}
	}
	types := make([]string, len(e.TypeArguments))
	for i, t := range e.TypeArguments {
		types[i] = cppType(t)
	}
	call := f.Symbol + "<" + strings.Join(types, ", ") + ">(" + strings.Join(arguments, ", ") + ")"
	body := call + ";"
	if result != TypeVoid {
		body = "return " + body
	}
	return "+[](" + strings.Join(declarations, ", ") + ") noexcept -> " + cppType(result) + " { " + body + " }"
}
