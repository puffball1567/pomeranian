package kir

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeAndDualBackendIntrinsicFallback(t *testing.T) {
	move, ok := BuiltinIntrinsic(CPPMoveIntrinsic)
	if !ok {
		t.Fatal("C++ move intrinsic is absent")
	}
	constant := Expression{Op: "constant", Type: TypeConstInt, Value: "42"}
	variable := Expression{Op: "variable", Type: TypeU32, Name: "value"}
	moved := Expression{Op: "intrinsic", Type: TypeU32, Intrinsic: CPPMoveIntrinsic, Arguments: []Expression{variable}}
	module := Module{
		Version: Version, Name: "intrinsic_fallback", Entry: "kir_result",
		Intrinsics: []Intrinsic{move},
		Functions: []Function{{
			Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
			Body: []Statement{
				{Op: "declare", Name: "value", Type: TypeU32, Value: &constant},
				{Op: "return", Value: &moved},
			},
		}},
	}
	encoded, summary, err := Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	reencoded, secondSummary, err := Encode(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, reencoded) || summary.Digest != secondSummary.Digest || summary.IntrinsicCount != 1 {
		t.Fatalf("KIR encoding is not stable: %#v %#v", summary, secondSummary)
	}

	goSource, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(goSource, []byte("std::move")) || !bytes.Contains(goSource, []byte("return l0")) {
		t.Fatalf("Go fallback was not selected:\n%s", goSource)
	}
	cppSource, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cppSource, []byte("std::move(l0)")) || !bytes.Contains(cppSource, []byte("extern \"C\" std::uint32_t kir_result")) {
		t.Fatalf("native C++ intrinsic lowering was not selected:\n%s", cppSource)
	}

	runGeneratedGo(t, goSource, "42")
	runGeneratedCPP(t, cppSource, "42")
}

func TestValidateRejectsUndeclaredIntrinsic(t *testing.T) {
	value := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	move := Expression{Op: "intrinsic", Type: TypeU32, Intrinsic: CPPMoveIntrinsic, Arguments: []Expression{value}}
	module := Module{Version: Version, Name: "invalid", Entry: "result", Functions: []Function{{
		Name: "Result", Symbol: "result", Result: TypeU32, ExportC: true,
		Body: []Statement{{Op: "return", Value: &move}},
	}}}
	if err := Validate(module); err == nil || !strings.Contains(err.Error(), "is not declared") {
		t.Fatalf("Validate error = %v", err)
	}
}

func TestValidateRejectsMalformedABIAndTypedConstants(t *testing.T) {
	valid := func() Module {
		value := Expression{Op: "constant", Type: TypeConstInt, Value: "1"}
		return Module{Version: Version, Name: "checked", Entry: "result", Functions: []Function{{
			Name: "Result", Symbol: "result", Result: TypeU8, ExportC: true,
			Body: []Statement{{Op: "return", Value: &value}},
		}}}
	}
	tests := []struct {
		name string
		edit func(*Module)
		want string
	}{
		{"entry requires C ABI", func(module *Module) { module.Functions[0].ExportC = false }, "stable C ABI"},
		{"generic C ABI", func(module *Module) {
			module.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
		}, "cannot export an uninstantiated template"},
		{"typed overflow", func(module *Module) {
			module.Functions[0].Body[0].Value = &Expression{Op: "constant", Type: TypeU8, Value: "256"}
		}, "outside u8"},
		{"ambiguous return", func(module *Module) {
			module.Functions[0].Body[0].Name = "unrelated"
		}, "return contains unrelated fields"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			module := valid()
			test.edit(&module)
			if err := Validate(module); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Validate error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestPortableTemplateUsesGoGenericAndCPPTemplate(t *testing.T) {
	move, _ := BuiltinIntrinsic(CPPMoveIntrinsic)
	typeT := ParameterType("T")
	value := Expression{Op: "variable", Type: typeT, Name: "value"}
	moved := Expression{Op: "intrinsic", Type: typeT, Intrinsic: CPPMoveIntrinsic, Arguments: []Expression{value}}
	constant := Expression{Op: "constant", Type: TypeConstInt, Value: "42"}
	call := Expression{
		Op: "call", Type: TypeU32, Target: "identity", TypeArguments: []Type{TypeU32},
		Arguments: []Expression{constant},
	}
	module := Module{
		Version: Version, Name: "portable_template", Entry: "kir_result", Intrinsics: []Intrinsic{move},
		Functions: []Function{
			{
				Name: "Identity", Symbol: "identity", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
				Parameters: []Value{{Name: "value", Type: typeT}}, Result: typeT,
				Body: []Statement{{Op: "return", Value: &moved}},
			},
			{
				Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
				Body: []Statement{{Op: "return", Value: &call}},
			},
		},
	}
	goSource, err := EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(goSource, []byte("func Identity[T any]")) || !bytes.Contains(goSource, []byte("Identity[uint32]")) || bytes.Contains(goSource, []byte("std::move")) {
		t.Fatalf("portable Go template lowering is incomplete:\n%s", goSource)
	}
	if !bytes.Contains(cppSource, []byte("template <typename T>")) || !bytes.Contains(cppSource, []byte("std::move(p0)")) || !bytes.Contains(cppSource, []byte("identity<std::uint32_t>")) {
		t.Fatalf("native C++ template lowering is incomplete:\n%s", cppSource)
	}
	runGeneratedGo(t, goSource, "42")
	runGeneratedCPP(t, cppSource, "42")
}

func TestPortableIntegerConstraintGenerics(t *testing.T) {
	typeT := ParameterType("T")
	left := Expression{Op: "variable", Type: typeT, Name: "left"}
	right := Expression{Op: "variable", Type: typeT, Name: "right"}
	sum := Expression{Op: "binary", Type: typeT, Operator: "+", Arguments: []Expression{left, right}}
	call := Expression{
		Op: "call", Type: TypeU32, Target: "sum", TypeArguments: []Type{TypeU32},
		Arguments: []Expression{{Op: "constant", Type: TypeConstInt, Value: "20"}, {Op: "constant", Type: TypeConstInt, Value: "22"}},
	}
	module := Module{
		Version: Version, Name: "integer_constraint", Entry: "kir_result",
		Functions: []Function{
			{
				Name: "Sum", Symbol: "sum", TypeParameters: []TypeParameter{{Name: "T", Constraint: "integer"}},
				Parameters: []Value{{Name: "left", Type: typeT}, {Name: "right", Type: typeT}}, Result: typeT,
				Body: []Statement{{Op: "return", Value: &sum}},
			},
			{
				Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
				Body: []Statement{{Op: "return", Value: &call}},
			},
		},
	}
	goSource, err := EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(goSource, []byte("~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64")) ||
		!bytes.Contains(cppSource, []byte("template <kir_integer T>")) {
		t.Fatalf("integer type constraint was not preserved across backends:\nGo:\n%s\nC++:\n%s", goSource, cppSource)
	}
	runGeneratedGoAgainstHandwritten(t, goSource, `
func handwrittenIntegerSum[T interface{ ~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 }](left, right T) T { return left + right }
func handwrittenOwnershipResult() uint32 { return handwrittenIntegerSum[uint32](20, 22) }
`)
	runGeneratedCPP(t, cppSource, "42")

	invalid := module
	invalid.Functions = append([]Function(nil), module.Functions...)
	invalid.Functions[1].Body = append([]Statement(nil), module.Functions[1].Body...)
	invalidCall := *invalid.Functions[1].Body[0].Value
	invalidCall.TypeArguments = []Type{TypeBool}
	invalid.Functions[1].Body[0].Value = &invalidCall
	if err := Validate(invalid); err == nil || !strings.Contains(err.Error(), "does not satisfy integer constraint") {
		t.Fatalf("non-integer specialization validation error = %v", err)
	}
}

func TestPortableComparableConstraintGenerics(t *testing.T) {
	typeT := ParameterType("T")
	left := Expression{Op: "variable", Type: typeT, Name: "left"}
	right := Expression{Op: "variable", Type: typeT, Name: "right"}
	equal := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{left, right}}
	call := Expression{
		Op: "call", Type: TypeBool, Target: "equal", TypeArguments: []Type{TypeBool},
		Arguments: []Expression{{Op: "constant", Type: TypeConstBool, Value: "true"}, {Op: "constant", Type: TypeConstBool, Value: "true"}},
	}
	returnValue := func(value string) Statement {
		constant := Expression{Op: "constant", Type: TypeConstInt, Value: value}
		return Statement{Op: "return", Value: &constant}
	}
	module := Module{
		Version: Version, Name: "comparable_constraint", Entry: "kir_result",
		Functions: []Function{
			{
				Name: "Equal", Symbol: "equal", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}},
				Parameters: []Value{{Name: "left", Type: typeT}, {Name: "right", Type: typeT}}, Result: TypeBool,
				Body: []Statement{{Op: "return", Value: &equal}},
			},
			{
				Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
				Body: []Statement{{Op: "if", Condition: &call, Then: []Statement{returnValue("42")}, Else: []Statement{returnValue("0")}}},
			},
		},
	}
	goSource, err := EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(goSource, []byte("func Equal[T comparable]")) || !bytes.Contains(cppSource, []byte("template <kir_records::comparable T>")) {
		t.Fatalf("comparable constraint was not preserved by both emitters:\nGo:\n%s\nC++:\n%s", goSource, cppSource)
	}
	runGeneratedGoAgainstHandwritten(t, goSource, `
func handwrittenEqual[T comparable](left, right T) bool { return left == right }
func handwrittenOwnershipResult() uint32 { if handwrittenEqual(true, true) { return 42 }; return 0 }
`)
	runGeneratedCPP(t, cppSource, "42")

	invalid := module
	invalid.Functions = append([]Function(nil), module.Functions...)
	invalid.Functions[1].Body = append([]Statement(nil), module.Functions[1].Body...)
	invalidCall := *invalid.Functions[1].Body[0].Condition
	invalidCall.TypeArguments = []Type{FunctionType(nil, TypeU32)}
	invalid.Functions[1].Body[0].Condition = &invalidCall
	if err := Validate(invalid); err == nil || !strings.Contains(err.Error(), "does not satisfy comparable constraint") {
		t.Fatalf("non-portable comparable specialization validation error = %v", err)
	}
	invalidAny := module
	invalidAny.Functions = append([]Function(nil), module.Functions...)
	invalidAny.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
	if err := Validate(invalidAny); err == nil || !strings.Contains(err.Error(), "binary == is invalid") {
		t.Fatalf("unconstrained generic comparison validation error = %v", err)
	}
}

func TestOwnershipInferenceMatchesHandwrittenGoAndEmitsAutomaticCPPBorrows(t *testing.T) {
	typeT := ParameterType("T")
	constant := Expression{Op: "constant", Type: TypeConstInt, Value: "42"}
	call := Expression{
		Op: "call", Type: TypeU32, Target: "observe", TypeArguments: []Type{TypeU32},
		Arguments: []Expression{{Op: "constant", Type: TypeConstInt, Value: "9"}},
	}
	module := Module{
		Version: Version, Name: "automatic_borrow", Entry: "kir_result",
		Functions: []Function{
			{
				Name: "Observe", Symbol: "observe", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
				Parameters: []Value{{Name: "value", Type: typeT}}, Result: TypeU32,
				Body: []Statement{{Op: "return", Value: &constant}},
			},
			{
				Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
				Body: []Statement{{Op: "return", Value: &call}},
			},
		},
	}
	resolved := InferOwnership(module)
	if got := resolved.Functions[0].Parameters[0].Ownership; got != OwnershipBorrow {
		t.Fatalf("inferred ownership = %q, want %q", got, OwnershipBorrow)
	}
	encoded, _, err := Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(encoded, []byte(`"ownership": "borrow"`)) {
		t.Fatalf("serialized KIR does not record inferred borrow:\n%s", encoded)
	}
	goSource, err := EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cppSource, []byte("const T& p0")) {
		t.Fatalf("C++ read-only parameter is not borrowed:\n%s", cppSource)
	}
	if bytes.Contains(goSource, []byte("borrow")) || !bytes.Contains(goSource, []byte("func Observe[T any]")) {
		t.Fatalf("Go ownership erasure changed portable source:\n%s", goSource)
	}
	runGeneratedGoAgainstHandwritten(t, goSource, `
func handwrittenObserve[T any](value T) uint32 { return 42 }
func handwrittenOwnershipResult() uint32 { return handwrittenObserve(uint32(9)) }
`)
	runGeneratedCPP(t, cppSource, "42")
}

func TestOwnershipInferenceRejectsBorrowConsumeAndUseAfterConsume(t *testing.T) {
	move, _ := BuiltinIntrinsic(CPPMoveIntrinsic)
	typeT := ParameterType("T")
	variable := func(name string) Expression { return Expression{Op: "variable", Type: typeT, Name: name} }
	moved := func(name string) Expression {
		return Expression{Op: "intrinsic", Type: typeT, Intrinsic: CPPMoveIntrinsic, Arguments: []Expression{variable(name)}}
	}
	entryValue := Expression{Op: "constant", Type: TypeConstInt, Value: "0"}
	entry := Function{Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true, Body: []Statement{{Op: "return", Value: &entryValue}}}

	t.Run("borrow cannot be consumed", func(t *testing.T) {
		module := Module{Version: Version, Name: "borrow_consume", Entry: "kir_result", Intrinsics: []Intrinsic{move}, Functions: []Function{
			{
				Name: "Borrowed", Symbol: "borrowed", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
				Parameters: []Value{{Name: "value", Type: typeT, Ownership: OwnershipBorrow}}, Result: typeT,
				Body: []Statement{{Op: "return", Value: ptrExpression(moved("value"))}},
			},
			entry,
		}}
		if err := Validate(module); err == nil || !strings.Contains(err.Error(), "borrowed value value cannot be consumed") {
			t.Fatalf("Validate error = %v", err)
		}
	})

	t.Run("forwarded consume invalidates owner", func(t *testing.T) {
		consumeCall := Expression{Op: "call", Type: typeT, Target: "consume", TypeArguments: []Type{typeT}, Arguments: []Expression{variable("value")}}
		module := Module{Version: Version, Name: "use_after_consume", Entry: "kir_result", Intrinsics: []Intrinsic{move}, Functions: []Function{
			{
				Name: "Consume", Symbol: "consume", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
				Parameters: []Value{{Name: "value", Type: typeT}}, Result: typeT,
				Body: []Statement{{Op: "return", Value: ptrExpression(moved("value"))}},
			},
			{
				Name: "Forward", Symbol: "forward", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
				Parameters: []Value{{Name: "value", Type: typeT}}, Result: typeT,
				Body: []Statement{
					{Op: "declare", Name: "taken", Type: typeT, Value: &consumeCall},
					{Op: "return", Value: ptrExpression(variable("value"))},
				},
			},
			entry,
		}}
		if err := Validate(module); err == nil || !strings.Contains(err.Error(), "ownership value value is used after consume") {
			t.Fatalf("Validate error = %v", err)
		}
	})

	t.Run("branch consume invalidates joined owner", func(t *testing.T) {
		condition := Expression{Op: "constant", Type: TypeConstBool, Value: "true"}
		module := Module{Version: Version, Name: "branch_consume", Entry: "kir_result", Intrinsics: []Intrinsic{move}, Functions: []Function{
			{
				Name: "Branch", Symbol: "branch", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
				Parameters: []Value{{Name: "value", Type: typeT}}, Result: typeT,
				Body: []Statement{
					{Op: "if", Condition: &condition, Then: []Statement{{Op: "declare", Name: "taken", Type: typeT, Value: ptrExpression(moved("value"))}}},
					{Op: "return", Value: ptrExpression(variable("value"))},
				},
			},
			entry,
		}}
		if err := Validate(module); err == nil || !strings.Contains(err.Error(), "ownership value value is used after consume") {
			t.Fatalf("Validate branch consume error = %v", err)
		}
	})
}

func TestCPPInternalMutableBorrowRequiresExclusiveVariable(t *testing.T) {
	typeT := ParameterType("T")
	constant := Expression{Op: "constant", Type: TypeConstInt, Value: "5"}
	variable := Expression{Op: "variable", Type: TypeU32, Name: "value"}
	call := Expression{Op: "call", Type: TypeU32, Target: "mutate", TypeArguments: []Type{TypeU32}, Arguments: []Expression{variable}}
	module := Module{Version: Version, Name: "mutable_borrow", Entry: "kir_result", Functions: []Function{
		{
			Name: "Mutate", Symbol: "mutate", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
			Parameters: []Value{{Name: "value", Type: typeT, Ownership: OwnershipBorrowMut}}, Result: TypeU32,
			Body: []Statement{{Op: "return", Value: &constant}},
		},
		{
			Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
			Body: []Statement{
				{Op: "declare", Name: "value", Type: TypeU32, Value: &constant},
				{Op: "return", Value: &call},
			},
		},
	}}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cppSource, []byte("T& p0")) {
		t.Fatalf("C++ mutable borrow is not a reference:\n%s", cppSource)
	}
	runGeneratedCPP(t, cppSource, "5")

	bad := module
	bad.Functions = append([]Function(nil), module.Functions...)
	bad.Functions[1].Body = append([]Statement(nil), module.Functions[1].Body...)
	badCall := call
	badCall.Arguments = []Expression{{Op: "constant", Type: TypeConstInt, Value: "5"}}
	bad.Functions[1].Body[1].Value = &badCall
	if err := Validate(bad); err == nil || !strings.Contains(err.Error(), "requires a variable") {
		t.Fatalf("Validate mutable-borrow temporary error = %v", err)
	}

	aliasCall := Expression{Op: "call", Type: TypeU32, Target: "alias", TypeArguments: []Type{TypeU32}, Arguments: []Expression{variable, variable}}
	aliasModule := Module{Version: Version, Name: "mutable_alias", Entry: "kir_result", Functions: []Function{
		{
			Name: "Alias", Symbol: "alias", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
			Parameters: []Value{
				{Name: "left", Type: typeT, Ownership: OwnershipBorrowMut},
				{Name: "right", Type: typeT, Ownership: OwnershipBorrow},
			}, Result: TypeU32, Body: []Statement{{Op: "return", Value: &constant}},
		},
		{
			Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
			Body: []Statement{
				{Op: "declare", Name: "value", Type: TypeU32, Value: &constant},
				{Op: "return", Value: &aliasCall},
			},
		},
	}}
	if err := Validate(aliasModule); err == nil || !strings.Contains(err.Error(), "ownership alias value is incompatible") {
		t.Fatalf("Validate mutable-borrow alias error = %v", err)
	}
}

func TestOwnershipInferenceKeepsReboundParameterAsValue(t *testing.T) {
	typeT := ParameterType("T")
	parameter := Expression{Op: "variable", Type: typeT, Name: "value"}
	call := Expression{Op: "call", Type: TypeU32, Target: "replace", TypeArguments: []Type{TypeU32}, Arguments: []Expression{{Op: "constant", Type: TypeConstInt, Value: "3"}}}
	module := Module{Version: Version, Name: "parameter_rebind", Entry: "kir_result", Functions: []Function{
		{
			Name: "Replace", Symbol: "replace", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
			Parameters: []Value{{Name: "value", Type: typeT}}, Result: typeT,
			Body: []Statement{
				{Op: "assign", Name: "value", Type: typeT, Value: &parameter},
				{Op: "return", Value: &parameter},
			},
		},
		{Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true, Body: []Statement{
			{Op: "return", Value: &call},
		}},
	}}
	resolved := InferOwnership(module)
	if got := resolved.Functions[0].Parameters[0].Ownership; got != OwnershipValue {
		t.Fatalf("rebound parameter ownership = %q, want value", got)
	}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cppSource, []byte("replace(const T&")) {
		t.Fatalf("rebound C++ parameter was incorrectly borrowed:\n%s", cppSource)
	}
	runGeneratedCPP(t, cppSource, "3")

	borrowed := module
	borrowed.Functions = append([]Function(nil), module.Functions...)
	borrowed.Functions[0].Parameters = append([]Value(nil), module.Functions[0].Parameters...)
	borrowed.Functions[0].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(borrowed); err == nil || !strings.Contains(err.Error(), "cannot rebind borrowed parameter value") {
		t.Fatalf("Validate borrowed rebind error = %v", err)
	}
}

func TestGeneratedCPPOwnershipUsesRAIIWithoutManualFree(t *testing.T) {
	cppSource := generatedOwnershipRAIISource(t)
	if bytes.Contains(cppSource, []byte("free(")) || !bytes.Contains(cppSource, []byte("T p0")) {
		t.Fatalf("C++ consume contract is not an owned RAII value:\n%s", cppSource)
	}
	runStandaloneCPP(t, cppSource, nil)
}

func TestGeneratedCPPOwnershipMemorySafety(t *testing.T) {
	source := generatedOwnershipRAIISource(t)
	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		cpp, err := exec.LookPath("c++")
		if err != nil {
			t.Skip("C++ compiler is not installed")
		}
		binary := buildStandaloneCPP(t, source, cpp, nil)
		command := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected KIR ownership RAII: %v\n%s", err, output)
		}
	})
	t.Run("ASan", func(t *testing.T) {
		cpp, err := exec.LookPath("g++")
		if err != nil {
			t.Skip("G++ AddressSanitizer is not available")
		}
		binary := buildStandaloneCPP(t, source, cpp, []string{"-fsanitize=address", "-fno-omit-frame-pointer"})
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected KIR ownership RAII: %v\n%s", err, output)
		}
	})
	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		cpp, err := exec.LookPath("clang++")
		if err != nil {
			t.Skip("Clang++ LeakSanitizer is not available")
		}
		binary := buildStandaloneCPP(t, source, cpp, []string{"-fsanitize=leak", "-fno-omit-frame-pointer"})
		output, err := runStandaloneLSan(binary, filepath.Join(t.TempDir(), "kir-lsan"))
		if err != nil && strings.Contains(string(output), "LeakSanitizer does not work under ptrace") {
			t.Skip("LSan does not work under ptrace for KIR ownership RAII")
		}
		if err != nil {
			t.Fatalf("LSan rejected KIR ownership RAII: %v\n%s", err, output)
		}
	})
	t.Run("UBSan", func(t *testing.T) {
		cpp, err := exec.LookPath("clang++")
		if err != nil {
			t.Skip("Clang++ UndefinedBehaviorSanitizer is not available")
		}
		binary := buildStandaloneCPP(t, source, cpp, []string{"-fsanitize=undefined", "-fno-sanitize-recover=all", "-fno-omit-frame-pointer"})
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected KIR ownership RAII: %v\n%s", err, output)
		}
	})
}

func runStandaloneLSan(binary, logPrefix string) ([]byte, error) {
	var lastOutput []byte
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		command := exec.Command(binary)
		options := "LSAN_OPTIONS=exitcode=23:verbosity=2:log_threads=1"
		if attempt == 0 {
			options += ":log_path=" + logPrefix
		}
		command.Env = append(os.Environ(), options)
		output, err := command.CombinedOutput()
		detail := append([]byte(nil), output...)
		paths, _ := filepath.Glob(logPrefix + ".*")
		for _, path := range paths {
			if report, readErr := os.ReadFile(path); readErr == nil {
				detail = append(detail, report...)
			}
		}
		if err == nil || len(detail) != 0 {
			return detail, err
		}
		lastOutput, lastErr = detail, err
	}
	return lastOutput, lastErr
}

func generatedOwnershipRAIISource(t *testing.T) []byte {
	t.Helper()
	typeT := ParameterType("T")
	constant := Expression{Op: "constant", Type: TypeConstInt, Value: "7"}
	call := Expression{Op: "call", Type: TypeU32, Target: "drop", TypeArguments: []Type{TypeU32}, Arguments: []Expression{{Op: "constant", Type: TypeConstInt, Value: "1"}}}
	module := Module{Version: Version, Name: "raii_consume", Entry: "kir_result", Functions: []Function{
		{
			Name: "Drop", Symbol: "drop", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
			Parameters: []Value{{Name: "value", Type: typeT, Ownership: OwnershipConsume}}, Result: TypeU32,
			Body: []Statement{{Op: "return", Value: &constant}},
		},
		{Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true, Body: []Statement{{Op: "return", Value: &call}}},
	}}
	cppSource, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := `
struct OwnershipProbe {
  static int allocations;
  int* value;
  OwnershipProbe() : value(new int(7)) { ++allocations; }
  OwnershipProbe(const OwnershipProbe&) = delete;
  OwnershipProbe& operator=(const OwnershipProbe&) = delete;
  OwnershipProbe(OwnershipProbe&& other) noexcept : value(std::exchange(other.value, nullptr)) {}
  OwnershipProbe& operator=(OwnershipProbe&&) = delete;
  ~OwnershipProbe() { if (value != nullptr) { delete value; --allocations; } }
};
int OwnershipProbe::allocations = 0;
int main() {
  OwnershipProbe value;
  if (drop<OwnershipProbe>(std::move(value)) != 7U) return 1;
  return OwnershipProbe::allocations == 0 ? 0 : 2;
}
`
	return append(cppSource, []byte(harness)...)
}

func ptrExpression(value Expression) *Expression { return &value }

func runGeneratedGo(t *testing.T, source []byte, expected string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("Go compiler is not installed")
	}
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":            []byte("module generated\n\ngo 1.23\n"),
		"generated.go":      source,
		"generated_test.go": []byte("package generated\n\nimport \"testing\"\n\nfunc TestGeneratedResult(t *testing.T) { if got := Result(); got != " + expected + " { t.Fatalf(\"Result() = %d\", got) } }\n"),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = os.Environ()
	if os.Getenv("GOCACHE") == "" {
		command.Env = append(command.Env, "GOCACHE="+filepath.Join(dir, ".gocache"))
	}
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Go failed: %v\n%s\n%s", err, output, source)
	}
}

func runGeneratedGoAgainstHandwritten(t *testing.T, source []byte, oracle string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("Go compiler is not installed")
	}
	dir := t.TempDir()
	testSource := "package generated\n\nimport \"testing\"\n" + oracle + `
func TestGeneratedMatchesHandwritten(t *testing.T) {
  if got, want := Result(), handwrittenOwnershipResult(); got != want {
    t.Fatalf("generated KIR result = %d, handwritten Go = %d", got, want)
  }
}
`
	files := map[string][]byte{
		"go.mod":            []byte("module generated\n\ngo 1.23\n"),
		"generated.go":      source,
		"generated_test.go": []byte(testSource),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, ".gocache"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Go differs from handwritten oracle: %v\n%s\n%s", err, output, source)
	}
}

func runGeneratedCPP(t *testing.T, source []byte, expected string) {
	t.Helper()
	cpp, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler is not installed")
	}
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "generated.cpp")
	harnessPath := filepath.Join(dir, "harness.cpp")
	binary := filepath.Join(dir, "check")
	source = append([]byte("// @koichiro\n"), source...)
	if err := os.WriteFile(sourcePath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	harness := "// @koichiro\n#include <cstdint>\nextern \"C\" std::uint32_t kir_result() noexcept;\nint main() { return kir_result() == " + expected + "U ? 0 : 1; }\n"
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	checkGeneratedCPPTestKoichiro(t, sourcePath, harnessPath)
	compile := exec.Command(cpp, "-std=c++20", "-Wall", "-Wextra", "-Werror", sourcePath, harnessPath, "-o", binary)
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("generated C++ failed: %v\n%s\n%s", err, output, source)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("generated C++ result failed: %v\n%s", err, output)
	}
}

func runStandaloneCPP(t *testing.T, source []byte, extraFlags []string) {
	t.Helper()
	cpp, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler is not installed")
	}
	binary := buildStandaloneCPP(t, source, cpp, extraFlags)
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=1:halt_on_error=1", "LSAN_OPTIONS=exitcode=23", "UBSAN_OPTIONS=halt_on_error=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated C++ result failed: %v\n%s", err, output)
	}
}

func buildStandaloneCPP(t *testing.T, source []byte, cpp string, extraFlags []string) string {
	t.Helper()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "generated.cpp")
	binary := filepath.Join(dir, "check")
	if err := os.WriteFile(sourcePath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	arguments := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror"}
	arguments = append(arguments, extraFlags...)
	arguments = append(arguments, sourcePath, "-o", binary)
	compile := exec.Command(cpp, arguments...)
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("generated C++ failed: %v\n%s\n%s", err, output, source)
	}
	return binary
}
