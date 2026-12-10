package kir

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
)

func hasCPPReturnsInto(functions []Function) bool {
	return slices.ContainsFunc(functions, func(f Function) bool { return f.CPPReturnsInto != "" })
}

// @returns_into declares input dependencies; it does not assert that the
// function never hands ownership of a fresh allocation to the caller.
func validateCPPReturnsIntoAllocation(code string) error {
	for _, token := range cppBorrowTokens.FindAllString(code, -1) {
		switch token {
		case "new", "malloc", "calloc", "realloc", "aligned_alloc":
			return fmt.Errorf("@returns_into requires a non-owning adapter without explicit allocation via %s", token)
		}
	}
	return nil
}

func cppReturnsIntoNativeType(f Function) string {
	value, _ := foreignPointerOptionalValue(f.Result)
	return "const " + cppType(value) + "*"
}

func cppReturnsIntoResult(f Function, call string) (string, string) {
	buffer := slices.Index(f.ForeignCPP.ParameterPassing, "const-buffer")
	array := "p" + strconv.Itoa(buffer)
	length, _, _ := ArrayInfo(f.Parameters[buffer].Type)
	result := cppType(f.Result)
	if length == 0 {
		if f.CPPNullable {
			return cppReturnsIntoNativeType(f), cppReturnsIntoPointer(f, call) + "  (void)kir_pointer;\n  return " + result + "{};\n"
		}
		return cppReturnsIntoNativeType(f), "  (void)" + call + ";\n  return " + result + "{};\n"
	}
	// Koichiro's provenance contract alone does not prove that the result is
	// dereferenceable. Address arithmetic proposes an index; equality with the
	// actual element confirms membership before copying from the live snapshot.
	value, _ := foreignPointerOptionalValue(f.Result)
	elementSize := "sizeof(" + cppType(value) + ")"
	absent := "return " + result + "{};\n"
	body := "  const auto kir_base = reinterpret_cast<std::uintptr_t>(" + array + ".data());\n" +
		cppReturnsIntoPointer(f, call) +
		"  if (kir_pointer == nullptr) " + absent +
		"  const auto kir_address = reinterpret_cast<std::uintptr_t>(kir_pointer);\n" +
		"  if (kir_address < kir_base) " + absent +
		"  const auto kir_offset = kir_address - kir_base;\n" +
		"  const auto kir_index = kir_offset / " + elementSize + ";\n" +
		"  if (kir_offset % " + elementSize + " != 0 || kir_index >= " + strconv.FormatUint(length, 10) + ") " + absent +
		"  if (&" + array + "[kir_index] != kir_pointer) " + absent +
		"  return " + result + "{true, " + array + "[kir_index]};\n"
	return cppReturnsIntoNativeType(f), body
}

func cppReturnsIntoPointer(f Function, call string) string {
	declaration := "  const auto* kir_pointer = " + call + ";"
	if f.CPPNullable {
		declaration += " // @nullable"
	}
	return declaration + "\n"
}

const cppReturnsIntoControl = `
// @koichiro
// @borrows(input)
inline const int* koichiro_returns_into_control(const int* input) noexcept {
  return &input[0];
}
// @refcheck file
`

func validateCPPReturnsIntoControl(data []byte, path string) error {
	if err := validateCPPNativeAxis(data, path, "@returns_into control", "references"); err != nil {
		return err
	}
	var report struct {
		Version  int
		Tool     string
		Findings []struct{ Code string }
		Coverage struct{ UnsafeVouches []json.RawMessage }
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid @returns_into control report: %w", err)
	}
	if report.Version != 1 || report.Tool != "koichiro" || report.Coverage.UnsafeVouches == nil || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("invalid @returns_into control coverage")
	}
	for _, f := range report.Findings {
		if f.Code == "REF_RETURN_UNDECLARED" {
			return nil
		}
	}
	return fmt.Errorf("@returns_into control did not detect REF_RETURN_UNDECLARED")
}
