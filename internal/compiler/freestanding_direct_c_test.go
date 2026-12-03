package compiler

import (
	"strings"
	"testing"
)

func TestDirectCUnderlyingTypeID(t *testing.T) {
	tests := map[string]string{
		"u8":                            "u8",
		"named:Word<u32>":               "u32",
		"named:Outer<named:Inner<u64>>": "u64",
		"array:4<named:Word<u32>>":      "array:4<named:Word<u32>>",
		"named:Pair<struct:{Low:u32}>":  "struct:{Low:u32}",
	}
	for input, want := range tests {
		if got := directCUnderlyingTypeID(input); got != want {
			t.Errorf("directCUnderlyingTypeID(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDirectCRejectsNonScalarAndNonExecutableIR(t *testing.T) {
	tests := []struct {
		name   string
		module FreestandingIRModule
		want   string
	}{
		{
			name: "floating result",
			module: FreestandingIRModule{
				Version: freestandingIRVersion, EntrySymbol: "entry",
				Functions: []FreestandingIRFunction{{
					GoName: "Result", Symbol: "entry", Results: []FreestandingIRValue{{Type: "unsupported:float32"}},
					ReturnExpression: &FreestandingIRExpression{Code: "constant", Type: "const-int", Value: "1"},
				}},
			},
			want: "outside the F2b bool/fixed-width-scalar subset",
		},
		{
			name: "missing executable body",
			module: FreestandingIRModule{
				Version: freestandingIRVersion, EntrySymbol: "entry",
				Functions: []FreestandingIRFunction{{GoName: "Result", Symbol: "entry", Results: []FreestandingIRValue{{Type: "u32"}}}},
			},
			want: "must contain exactly one executable single-return expression or scalar statement body",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoded, _, err := encodeFreestandingIR(test.module)
			if err != nil {
				t.Fatal(err)
			}
			_, err = emitFreestandingDirectC(encoded)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("emitFreestandingDirectC error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestDirectCRejectsMalformedScalarStatementBodies(t *testing.T) {
	constant := func(value string) *FreestandingIRExpression {
		return &FreestandingIRExpression{Code: "constant", Type: "const-int", Value: value}
	}
	boolean := &FreestandingIRExpression{Code: "constant", Type: "const-bool", Value: "true"}
	tests := []struct {
		name string
		body []FreestandingIRStatement
		want string
	}{
		{"missing declaration name", []FreestandingIRStatement{{Code: "declare", Type: "u32"}}, "lacks name or type"},
		{"duplicate declaration", []FreestandingIRStatement{{Code: "declare", Name: "x", Type: "u32"}, {Code: "declare", Name: "x", Type: "u32"}}, "redeclares x"},
		{"unknown assignment", []FreestandingIRStatement{{Code: "assign", Name: "x", Type: "u32", Expression: constant("1")}}, "target x is unresolved"},
		{"assignment type mismatch", []FreestandingIRStatement{{Code: "declare", Name: "x", Type: "u32"}, {Code: "assign", Name: "x", Type: "u16", Expression: constant("1")}}, "does not match target type u32"},
		{"missing return expression", []FreestandingIRStatement{{Code: "return"}}, "return must be the function's final statement and contain one expression"},
		{"non-final return", []FreestandingIRStatement{{Code: "return", Expression: constant("1")}, {Code: "return", Expression: constant("2")}}, "return must be the function's final statement"},
		{"missing if condition", []FreestandingIRStatement{{Code: "if"}, {Code: "return", Expression: constant("1")}}, "if condition must be boolean"},
		{"numeric if condition", []FreestandingIRStatement{{Code: "if", Condition: constant("1")}, {Code: "return", Expression: constant("1")}}, "if condition must be boolean"},
		{"ambiguous if fields", []FreestandingIRStatement{{Code: "if", Name: "x", Condition: boolean}, {Code: "return", Expression: constant("1")}}, "if contains scalar statement fields"},
		{"branch return", []FreestandingIRStatement{{Code: "if", Condition: boolean, Then: []FreestandingIRStatement{{Code: "return", Expression: constant("1")}}}, {Code: "return", Expression: constant("2")}}, "if branch: statement 0 return"},
		{"unknown statement", []FreestandingIRStatement{{Code: "branch", Expression: constant("1")}}, "code branch is unsupported"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			function := FreestandingIRFunction{Results: []FreestandingIRValue{{Type: "u32"}}, Body: test.body}
			_, err := directCFunctionBody(function, map[string]string{}, map[string]string{}, nil)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("directCFunctionBody error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestDirectCRejectsMalformedModuleContracts(t *testing.T) {
	constant := &FreestandingIRExpression{Code: "constant", Type: "const-int", Value: "1"}
	validFunction := func() FreestandingIRFunction {
		return FreestandingIRFunction{
			GoName: "Result", Symbol: "entry", Results: []FreestandingIRValue{{Type: "u32"}},
			ReturnExpression: constant,
		}
	}
	tests := []struct {
		name   string
		module FreestandingIRModule
		want   string
	}{
		{"wrong version", FreestandingIRModule{Version: freestandingIRVersion + 1}, "requires freestanding IR version"},
		{"missing entry", FreestandingIRModule{Version: freestandingIRVersion, EntrySymbol: "missing", Functions: []FreestandingIRFunction{validFunction()}}, "entry symbol missing is absent"},
		{"entry parameters", FreestandingIRModule{Version: freestandingIRVersion, EntrySymbol: "entry", Functions: []FreestandingIRFunction{func() FreestandingIRFunction {
			function := validFunction()
			function.Parameters = []FreestandingIRValue{{Name: "value", Type: "u8"}}
			return function
		}()}}, "must not have parameters"},
		{"floating parameter", FreestandingIRModule{Version: freestandingIRVersion, EntrySymbol: "entry", Functions: []FreestandingIRFunction{func() FreestandingIRFunction {
			function := validFunction()
			function.Parameters = []FreestandingIRValue{{Name: "value", Type: "unsupported:float32"}}
			return function
		}()}}, "parameter value"},
		{"both executable forms", FreestandingIRModule{Version: freestandingIRVersion, EntrySymbol: "entry", Functions: []FreestandingIRFunction{func() FreestandingIRFunction {
			function := validFunction()
			function.Body = []FreestandingIRStatement{{Code: "return", Expression: constant}}
			return function
		}()}}, "exactly one executable"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoded, _, err := encodeFreestandingIR(test.module)
			if err != nil {
				t.Fatal(err)
			}
			_, err = emitFreestandingDirectC(encoded)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("emitFreestandingDirectC error = %v, want %q", err, test.want)
			}
		})
	}
	if _, err := emitFreestandingDirectC([]byte("{")); err == nil || !strings.Contains(err.Error(), "decode freestanding IR") {
		t.Fatalf("malformed IR error = %v", err)
	}
}

func TestDirectCRejectsMalformedExpressions(t *testing.T) {
	constant := FreestandingIRExpression{Code: "constant", Type: "const-int", Value: "1"}
	functions := map[string]FreestandingIRFunction{
		"callee": {Symbol: "callee", Parameters: []FreestandingIRValue{{Name: "value", Type: "u32"}}},
	}
	tests := []struct {
		name       string
		expression FreestandingIRExpression
		parameters map[string]string
		want       string
	}{
		{"unsupported type", FreestandingIRExpression{Code: "constant", Type: "unsupported:float32", Value: "1"}, nil, "expression type unsupported:float32"},
		{"invalid boolean", FreestandingIRExpression{Code: "constant", Type: "bool", Value: "maybe"}, nil, "boolean constant maybe is invalid"},
		{"unknown variable", FreestandingIRExpression{Code: "variable", Type: "u32", Name: "missing"}, nil, "is not in scope"},
		{"conversion arity", FreestandingIRExpression{Code: "convert", Type: "u32", Target: "u32"}, nil, "conversion has 0 arguments"},
		{"floating conversion", FreestandingIRExpression{Code: "convert", Type: "u32", Target: "unsupported:float32", Arguments: []FreestandingIRExpression{constant}}, nil, "outside the scalar subset"},
		{"numeric to boolean", FreestandingIRExpression{Code: "convert", Type: "bool", Target: "bool", Arguments: []FreestandingIRExpression{constant}}, nil, "conversion to bool from const-int is unsupported"},
		{"missing call", FreestandingIRExpression{Code: "call", Type: "u32", Target: "missing"}, nil, "call target missing is absent"},
		{"call arity", FreestandingIRExpression{Code: "call", Type: "u32", Target: "callee"}, nil, "expects 1 arguments"},
		{"unary arity", FreestandingIRExpression{Code: "unary", Type: "u32", Operator: "-"}, nil, "unary - has 0 arguments"},
		{"logical not numeric", FreestandingIRExpression{Code: "unary", Type: "u32", Operator: "!", Arguments: []FreestandingIRExpression{constant}}, nil, "logical not requires a boolean operand"},
		{"binary arity", FreestandingIRExpression{Code: "binary", Type: "u32", Operator: "+", Arguments: []FreestandingIRExpression{constant}}, nil, "binary + has 1 arguments"},
		{"binary operator", FreestandingIRExpression{Code: "binary", Type: "u32", Operator: "&^", Arguments: []FreestandingIRExpression{constant, constant}}, nil, "binary operator &^ is unsupported"},
		{"division bool", FreestandingIRExpression{Code: "binary", Type: "bool", Operator: "/", Arguments: []FreestandingIRExpression{{Code: "variable", Type: "bool", Name: "left"}, {Code: "variable", Type: "bool", Name: "right"}}}, map[string]string{"left": "p0", "right": "p1"}, "requires a fixed-width integer result"},
		{"division mixed sign", FreestandingIRExpression{Code: "binary", Type: "i32", Operator: "/", Arguments: []FreestandingIRExpression{{Code: "variable", Type: "i32", Name: "left"}, {Code: "variable", Type: "u32", Name: "right"}}}, map[string]string{"left": "p0", "right": "p1"}, "incompatible operand types"},
		{"shift bool", FreestandingIRExpression{Code: "binary", Type: "bool", Operator: "<<", Arguments: []FreestandingIRExpression{{Code: "variable", Type: "bool", Name: "left"}, constant}}, map[string]string{"left": "p0"}, "requires a fixed-width integer result"},
		{"shift count bool", FreestandingIRExpression{Code: "binary", Type: "u32", Operator: ">>", Arguments: []FreestandingIRExpression{{Code: "variable", Type: "u32", Name: "left"}, {Code: "variable", Type: "bool", Name: "right"}}}, map[string]string{"left": "p0", "right": "p1"}, "requires an integer shift count"},
		{"logical numeric", FreestandingIRExpression{Code: "binary", Type: "bool", Operator: "&&", Arguments: []FreestandingIRExpression{constant, constant}}, nil, "requires boolean operands"},
		{"mixed signed ordering", FreestandingIRExpression{Code: "binary", Type: "bool", Operator: "<", Arguments: []FreestandingIRExpression{{Code: "variable", Type: "i32", Name: "left"}, {Code: "variable", Type: "u32", Name: "right"}}}, map[string]string{"left": "p0", "right": "p1"}, "requires compatible integer operands"},
		{"unknown code", FreestandingIRExpression{Code: "select", Type: "u32"}, nil, "expression code select is unsupported"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := directCExpression(test.expression, test.parameters, functions)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("directCExpression error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestDirectCDetectsSignedTypesNestedInExpressions(t *testing.T) {
	module := FreestandingIRModule{Functions: []FreestandingIRFunction{{
		Results: []FreestandingIRValue{{Type: "u32"}},
		ReturnExpression: &FreestandingIRExpression{
			Code: "convert", Type: "u32", Target: "u32",
			Arguments: []FreestandingIRExpression{{Code: "convert", Type: "i32", Target: "i32"}},
		},
	}}}
	if !directCModuleUsesSigned(module) {
		t.Fatal("nested signed conversion was not detected")
	}
}

func TestDirectCDetectsDivisionNestedInExpressions(t *testing.T) {
	module := FreestandingIRModule{Functions: []FreestandingIRFunction{{
		ReturnExpression: &FreestandingIRExpression{Code: "convert", Type: "u64", Target: "u64", Arguments: []FreestandingIRExpression{{
			Code: "binary", Type: "u32", Operator: "%", Arguments: []FreestandingIRExpression{{Code: "constant", Type: "const-int", Value: "7"}, {Code: "constant", Type: "const-int", Value: "3"}},
		}}},
	}}}
	if !directCModuleUsesDivision(module) {
		t.Fatal("nested remainder was not detected")
	}
}

func TestDirectCDetectsShiftNestedInExpressions(t *testing.T) {
	module := FreestandingIRModule{Functions: []FreestandingIRFunction{{
		ReturnExpression: &FreestandingIRExpression{Code: "convert", Type: "u64", Target: "u64", Arguments: []FreestandingIRExpression{{
			Code: "binary", Type: "u32", Operator: ">>", Arguments: []FreestandingIRExpression{{Code: "constant", Type: "const-int", Value: "7"}, {Code: "constant", Type: "const-int", Value: "1"}},
		}}},
	}}}
	if !directCModuleUsesShift(module) {
		t.Fatal("nested shift was not detected")
	}
}
