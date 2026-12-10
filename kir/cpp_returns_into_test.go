package kir

import (
	"strings"
	"testing"
)

func TestCPPReturnsIntoBorrowProfile(t *testing.T) {
	f := cppBorrowScalarFunction()
	f.CPPReturnsInto = "input"
	f.Result = pointerOptionType(TypeI64)
	f.ForeignCPP.ResultPassing = "optional-value-const-pointer-copy"
	f.ForeignCPP.ResultLifetime = "until-copy"
	if err := validateCPPBorrowProfile(f); err != nil {
		t.Fatal(err)
	}
	const native = `// @koichiro
// @borrows(input)
inline const std::int64_t* checked_borrow_weighted(std::int64_t bias,
  const std::int64_t* input, std::size_t count, std::int64_t scale,
  bool negative) noexcept { return count == 0 ? nullptr : &input[0]; }
`
	snapshot, err := cppNativeAnnotationSnapshot(native, []Function{f})
	if err != nil || !strings.Contains(snapshot, "/* @returns_into(input) */ inline") ||
		!strings.HasSuffix(snapshot, "\n// @refcheck file\n") {
		t.Fatalf("missing return contract: %v\n%s", err, snapshot)
	}
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f)}
	for name, change := range map[string]func(*Function){
		"wrong result element": func(f *Function) { f.Result = pointerOptionType(TypeU64) },
		"non-optional pointer": func(f *Function) {
			f.Result = TypeI64
			f.ForeignCPP.ResultPassing = "value-const-pointer-copy"
		},
		"mutable pointer": func(f *Function) { f.ForeignCPP.ResultPassing = "optional-value-pointer-copy" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := f
			contract := *f.ForeignCPP
			candidate.ForeignCPP = &contract
			change(&candidate)
			if err := validateCPPBorrowProfile(candidate); err == nil {
				t.Fatal("accepted incompatible return contract")
			}
		})
	}
	f.ForeignCPP.ResultLifetime = ""
	if err := validateCPPBorrowProof(f); err == nil {
		t.Fatal("a different return lifetime reused earlier verification")
	}
}
