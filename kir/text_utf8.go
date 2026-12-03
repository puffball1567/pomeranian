package kir

import "fmt"

func isTextUTF8(op string) bool {
	switch op {
	case "string-utf8-valid", "string-utf8-count", "string-utf8-decode", "string-utf8-encode",
		"string-utf8-at", "string-utf8-slice", "string-utf8-index-of", "string-utf8-last-index-of",
		"string-utf8-split", "string-utf8-split-n", "string-utf8-replace", "string-utf8-replace-all":
		return true
	}
	return false
}
func textUTF8ResultType(op string) Type {
	switch op {
	case "string-utf8-valid":
		return TypeBool
	case "string-utf8-count", "string-utf8-index-of", "string-utf8-last-index-of":
		return RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}})
	case "string-utf8-decode":
		return RecordType([]RecordField{{"ok", TypeBool}, {"value", DynamicArrayType(TypeU32)}})
	case "string-utf8-split", "string-utf8-split-n":
		return RecordType([]RecordField{{"ok", TypeBool}, {"value", DynamicArrayType(TypeString)}})
	case "string-utf8-at":
		return RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeU32}})
	}
	return checkedByteStringResultType()
}
func textUTF8Usage(m Module) (used, split bool) {
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			used = used || isTextUTF8(e.Op)
			split = split || e.Op == "string-utf8-split" || e.Op == "string-utf8-split-n"
		})
	}
	return used, split
}
func validateTextUTF8(e Expression) error {
	arity := 1
	second := TypeI64
	third := TypeI64
	switch e.Op {
	case "string-utf8-index-of", "string-utf8-last-index-of", "string-utf8-split":
		arity = 2
		second = TypeString
	case "string-utf8-split-n":
		arity = 3
		second = TypeString
	case "string-utf8-replace", "string-utf8-replace-all":
		arity = 3
		second, third = TypeString, TypeString
	case "string-utf8-at":
		arity = 2
	case "string-utf8-slice":
		arity = 3
	}
	if !isTextUTF8(e.Op) || len(e.Arguments) != arity || e.Type != textUTF8ResultType(e.Op) || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("UTF-8 operation has invalid arity, result or metadata")
	}
	if arity >= 2 && e.Arguments[1].Type != second {
		return fmt.Errorf("%s second operand requires %s", e.Op, second)
	}
	if arity == 3 && e.Arguments[2].Type != third {
		return fmt.Errorf("%s third operand requires %s", e.Op, third)
	}
	input := e.Arguments[0].Type
	if e.Op == "string-utf8-encode" {
		_, f, ok := ArrayInfo(input)
		d, dok := DynamicArrayInfo(input)
		if (!ok || f != TypeU32) && (!dok || d != TypeU32) {
			return fmt.Errorf("UTF-8 encoding requires fixed or owning uint32 code points")
		}
	} else if input != TypeString {
		return fmt.Errorf("UTF-8 validation/decoding requires a byte string")
	}
	return nil
}
func emitCPPTextUTF8(e Expression, args []string) string {
	switch e.Op {
	case "string-utf8-replace", "string-utf8-replace-all":
		all := e.Op == "string-utf8-replace-all"
		return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_utf8_replace<%s, %t>(kir_text_0, kir_text_1, kir_text_2); }())", cppType(e.Type), all)
	case "string-utf8-split", "string-utf8-split-n":
		limit := "-1"
		if e.Op == "string-utf8-split-n" {
			limit = "kir_text_2"
		}
		return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_utf8_split<%s>(kir_text_0, kir_text_1, %s); }())", cppType(e.Type), limit)
	case "string-utf8-index-of", "string-utf8-last-index-of":
		reverse := e.Op == "string-utf8-last-index-of"
		return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_utf8_search<%s, %t>(kir_text_0, kir_text_1); }())", cppType(e.Type), reverse)
	case "string-utf8-at":
		return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_utf8_at<%s>(kir_text_0, kir_text_1); }())", cppType(e.Type))
	case "string-utf8-slice":
		return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_utf8_slice<%s>(kir_text_0, kir_text_1, kir_text_2); }())", cppType(e.Type))
	}
	name := map[string]string{"string-utf8-valid": "valid", "string-utf8-count": "count", "string-utf8-decode": "decode", "string-utf8-encode": "encode"}[e.Op]
	template := ""
	if e.Op != "string-utf8-valid" {
		template = "<" + cppType(e.Type) + ">"
	}
	return fmt.Sprintf("([&]() noexcept -> %s { const auto& kir_text_0 = %s; return kir_utf8_%s%s(kir_text_0); }())", cppType(e.Type), args[0], name, template)
}
