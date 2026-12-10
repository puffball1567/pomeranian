package kir

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func cppBorrowTestFunction() Function {
	return Function{Name: "Read", Symbol: "read", RequireKoichiro: true, Parameters: []Value{{Name: "p0", Type: ArrayType(4, TypeI64), Ownership: OwnershipValue}}, Result: TypeI64, ForeignCPP: &ForeignCPP{Header: "checked.hpp", Symbol: "borrowed_sum", BorrowParameter: "input", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Only the memory borrow is verified.", ParameterPassing: []string{"const-buffer"}, NoEscape: true}}
}
func TestCPPBorrowProofBinding(t *testing.T) {
	f := cppBorrowTestFunction()
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("missing verification accepted")
	}
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f), evidence: CPPBorrowEvidence{Symbol: "borrowed_sum", Parameter: "input"}}
	if err := validateCPPBorrowProof(f); err != nil {
		t.Fatal(err)
	}
	copy := f
	copy.ForeignCPP = &ForeignCPP{}
	*copy.ForeignCPP = *f.ForeignCPP
	copy.ForeignCPP.Symbol = "changed"
	if validateCPPBorrowProof(copy) == nil {
		t.Fatal("proof replayed against another binding")
	}
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Function
	if err = json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.RequireKoichiro || validateCPPBorrowProof(decoded) == nil || strings.Contains(string(data), "koichiroBorrow") {
		t.Fatal("serialized data acquired verification authority")
	}
	m := Module{Functions: []Function{f}}
	e, err := CPPImportEvidence(m)
	if err != nil || len(e) != 1 {
		t.Fatal(err)
	}
	e[0].Symbol = "mutated"
	again, _ := CPPImportEvidence(m)
	if again[0].Symbol != "borrowed_sum" {
		t.Fatal("evidence alias")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = VerifyCPPImports(ctx, Module{}, CPPVerificationOptions{}); err == nil {
		t.Fatal("cancelled verification proceeded")
	}
}
func TestCPPBorrowReportsFailClosed(t *testing.T) {
	f := cppBorrowTestFunction()
	valid := `{"version":1,"tool":"koichiro","findings":[],"coverage":{"memoryFunctions":1,"verified":1,"adopted":1,"red":0,"trustedFrontier":[],"unsafeVouches":[],"flows":[{"entry":"borrowed_sum","verified":true,"blockers":[]}]}}`
	if err := validateCPPBorrowCheck([]byte(valid), []Function{f}, "", ""); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"{}", strings.Replace(valid, `"verified":1`, `"verified":0`, 1), strings.Replace(valid, `"findings":[]`, `"findings":[{}]`, 1), strings.Replace(valid, `"unsafeVouches":[]`, `"unsafeVouches":[{}]`, 1), strings.Replace(valid, `"trustedFrontier":[]`, `"trustedFrontier":["unknown"]`, 1), strings.Replace(valid, `"blockers":[]`, `"blockers":[{}]`, 1), strings.Replace(valid, `"entry":"borrowed_sum"`, `"entry":"wrong"`, 1)} {
		if validateCPPBorrowCheck([]byte(data), []Function{f}, "", "") == nil {
			t.Fatal("unchecked report accepted", data)
		}
	}
	contracts := `{"version":1,"tool":"koichiro","kind":"contract-set","contracts":[{"function":"borrowed_sum","effect":"@borrows","param":"input","file":"/checked.cpp","implementationSeen":true,"declaredBy":"inline","status":"verified"}]}`
	if err := validateCPPBorrowContracts([]byte(contracts), []Function{f}, "/checked.cpp"); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{{`"verified"`, `"green"`}, {`"verified"`, `"declared"`}, {`"implementationSeen":true`, `"implementationSeen":false`}, {`"input"`, `"other"`}, {`"/checked.cpp"`, `"/other.cpp"`}, {`"inline"`, `"overlay"`}, {`"@borrows"`, `"@frees"`}} {
		if validateCPPBorrowContracts([]byte(strings.Replace(contracts, change[0], change[1], 1)), []Function{f}, "/checked.cpp") == nil {
			t.Fatal("unverified contract accepted", change)
		}
	}
}

func TestCPPBorrowLeafSnapshot(t *testing.T) {
	valid := []byte("#pragma once\n// @koichiro\n#include <cstdint>\n")
	snapshot, err := cppBorrowHeaderSnapshot(valid, nil)
	if err != nil || strings.Contains(snapshot, "#pragma once") || !strings.Contains(snapshot, "#include <cstdint>") {
		t.Fatal("invalid frozen header", err)
	}
	for _, text := range []string{"#if 1\n#endif\n", "#define API bad\n", "#include \"local.hpp\"\n", "__FILE__", "#pragma pack(1)\n", "// continuation\\\n", "inline int f(){return *const_cast<int*>(p);}", "inline int f(){static int stored;return stored;}", "int* global;inline int f(){return 0;}"} {
		if _, err = cppBorrowHeaderSnapshot([]byte(text), nil); err == nil {
			t.Fatal("context-dependent header accepted", text)
		}
	}
}

func TestCPPBorrowReportLimits(t *testing.T) {
	b := cppVerificationBuffer{limit: 3}
	if _, err := io.Copy(&b, struct{ io.Reader }{strings.NewReader("abcdef")}); err == nil || b.Len() > 3 {
		t.Fatal("streaming report bypassed size limit")
	}
	if _, err := readCPPVerificationLimited(strings.NewReader("abcdef"), 3); err == nil {
		t.Fatal("oversized input accepted")
	}
}
