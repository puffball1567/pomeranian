package kir

import (
	"strings"
	"testing"
)

func TestCPPStringSearchSizeValidation(t *testing.T) {
	text := Expression{Op: "string-literal", Type: TypeString, Value: "610062"}
	needle := Expression{Op: "string-literal", Type: TypeString, Value: "62"}
	for _, op := range []string{"string-find", "string-find-last", "string-includes", "string-prefix", "string-suffix"} {
		for _, position := range []bool{false, true} {
			result := TypeBool
			if op == "string-find" || op == "string-find-last" {
				result = TypeI64
			}
			e := Expression{Op: op, Type: result, Arguments: []Expression{text, needle}}
			args := []string{"text", "needle"}
			if position {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "1"})
				args = append(args, "1")
			}
			if err := validateStringSearch(e); err != nil {
				t.Fatal(err)
			}
			code := emitCPPStringSearch(e, args)
			if strings.Count(code, "[[maybe_unused]] const auto kir_text_size = kir_string_size(kir_text_0);") != 1 {
				t.Fatal("length validation lost or Werror-unsafe unused size", op, position, code)
			}
		}
	}
}
