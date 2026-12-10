package kir

import (
	"encoding/json"
	"fmt"
	"strings"
)

type functionSignature struct {
	Parameters []Type `json:"parameters"`
	Result     Type   `json:"result"`
}

// FunctionType describes a capture-free callable with value parameters. Hosted
// strings use owning value semantics. Symbolic slots require a separate
// function-aware copy-value proof; foreign ABI callbacks use other contracts.
func FunctionType(parameters []Type, result Type) Type {
	if parameters == nil {
		parameters = []Type{}
	}
	data, _ := json.Marshal(functionSignature{parameters, result})
	return Type("function:" + string(data))
}

// FunctionInfo recognizes canonical value-ABI shapes. Validate separately
// checks parameter scope and copy-value bounds for symbolic signatures.
func FunctionInfo(typ Type) ([]Type, Type, bool) {
	if !strings.HasPrefix(string(typ), "function:") {
		return nil, "", false
	}
	var sig functionSignature
	if json.Unmarshal([]byte(strings.TrimPrefix(string(typ), "function:")), &sig) != nil || FunctionType(sig.Parameters, sig.Result) != typ {
		return nil, "", false
	}
	for _, p := range sig.Parameters {
		if !functionValueSlot(p) {
			return nil, "", false
		}
	}
	if sig.Result != TypeVoid && !functionValueSlot(sig.Result) {
		return nil, "", false
	}
	return sig.Parameters, sig.Result, true
}

func isFunctionValue(typ Type) bool { _, _, ok := FunctionInfo(typ); return ok }
func functionValueSlot(typ Type) bool {
	if _, parameter := parameterTypeName(typ); parameter {
		return true
	}
	if synchronizedCapability(typ) {
		return true
	}
	return isNativeEnum(typ) || typ == TypeString || isRuntimeType(typ) || isComplex(typ) || isDynamicArray(typ) && !isOwnedArray(typ) || isMap(typ) || isArray(typ) || isRecord(typ) && !isOwnedRecord(typ) || isFunctionValue(typ)
}

func validateFunctionValue(e Expression, functions map[string]Function) error {
	return validateFunctionValueForFunction(Function{}, e, functions)
}

func validateFunctionValueForFunction(function Function, e Expression, functions map[string]Function) error {
	if e.Op == "function-ref" {
		f, ok := functions[e.Target]
		if f.MustUseResult || f.hasParameterInvariants() {
			return fmt.Errorf("function-ref cannot preserve @must_use or @invariant on %s", f.Name)
		}
		if !ok || f.Throws || len(e.Arguments) != 0 || f.ExportC || f.ForeignCPP != nil {
			return fmt.Errorf("function-ref requires an ordinary nonthrowing function")
		}
		params, result, err := functionReferenceSignature(function, e, f)
		if err != nil {
			return err
		}
		if !isFunctionValue(e.Type) || e.Type != FunctionType(params, result) {
			return fmt.Errorf("function-ref signature mismatch")
		}
		return nil
	}
	if len(e.TypeArguments) != 0 {
		return fmt.Errorf("indirect calls do not accept type arguments")
	}
	if e.Target != "" || len(e.Arguments) == 0 {
		return fmt.Errorf("indirect-call requires a callable operand")
	}
	params, result, ok := FunctionInfo(e.Arguments[0].Type)
	if !ok || result != e.Type || len(params) != len(e.Arguments)-1 {
		return fmt.Errorf("indirect-call signature mismatch")
	}
	for i, p := range params {
		if !assignable(p, e.Arguments[i+1].Type) {
			return fmt.Errorf("indirect-call argument %d mismatch", i)
		}
		if arg := e.Arguments[i+1]; arg.Op == "constant" && isRuntimeInteger(p) {
			if err := validateIntegerConstant(p, arg.Value); err != nil {
				return err
			}
		}
	}
	return nil
}
