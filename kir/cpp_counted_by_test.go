package kir

import (
	"strings"
	"testing"
)

func TestCPPCountedBySnapshot(t *testing.T) {
	f := cppBorrowScalarFunction()
	f.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "count"}
	const header = `// @koichiro
// @borrows(input)
inline std::int64_t checked_borrow_weighted(std::int64_t bias,
    const std::int64_t* input, std::size_t count, std::int64_t scale,
    bool negative) noexcept { return bias; }
`
	out, err := cppNativeAnnotationSnapshot(header, []Function{f})
	if err != nil || !strings.Contains(out, "/* @counted_by(input: count) */ inline") ||
		!strings.HasSuffix(out, "\n// @spatial file\n") {
		t.Fatalf("missing counted snapshot: %v\n%s", err, out)
	}
	for name, source := range map[string]string{
		"wrong count position":       strings.Replace(header, "std::size_t count, std::int64_t scale", "std::size_t scale, std::int64_t count", 1),
		"another native symbol":      strings.Replace(header, "checked_borrow_weighted(", "other(", 1),
		"conflicting late directive": strings.Replace(header, "checked_borrow_weighted(", "checked_borrow_weighted(/* @counted_by(input: bias)\n*/ ", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := cppNativeAnnotationSnapshot(source, []Function{f}); err == nil {
				t.Fatal("incompatible native declaration accepted")
			}
		})
	}
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f)}
	f.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "bias"}
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("changed count name reused a proof")
	}
}

func TestCPPNativeAnnotationComposition(t *testing.T) {
	counted := cppBorrowScalarFunction()
	counted.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "count"}
	exclusive := counted
	exclusive.CPPCountedBy = nil
	exclusive.CPPUnique = "input"
	requests, err := cppNativeAnnotationRequests([]Function{counted, exclusive})
	if err != nil {
		t.Fatal(err)
	}
	f := requests[counted.ForeignCPP.Symbol]
	if f.CPPCountedBy == nil || f.CPPCountedBy.Count != "count" || f.CPPUnique != "input" {
		t.Fatalf("lost a contract on the shared definition: %+v", f)
	}
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f)}
	f.CPPUnique = "other"
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("a different exclusive pointer reused earlier verification")
	}
}
