package kir

import "fmt"

func isTextBase64(op string) bool {
	switch op {
	case "string-base64-encode", "string-base64-decode", "string-base64-encode-url", "string-base64-decode-url":
		return true
	}
	return false
}

func textBase64ResultType() Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: TypeString}})
}

func moduleUsesTextBase64(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || isTextBase64(e.Op) })
	}
	return found
}

func validateTextBase64(e Expression) error {
	if !isTextBase64(e.Op) || len(e.Arguments) != 1 || e.Arguments[0].Type != TypeString || e.Type != textBase64ResultType() ||
		e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("Base64 conversion requires one byte string, checked string result and no unrelated metadata")
	}
	return nil
}

func emitCPPTextBase64(e Expression, args []string) string {
	decode := e.Op == "string-base64-decode" || e.Op == "string-base64-decode-url"
	url := e.Op == "string-base64-encode-url" || e.Op == "string-base64-decode-url"
	return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_text_base64<%s, %t, %t>(kir_text_0); }())", cppType(e.Type), decode, url)
}
