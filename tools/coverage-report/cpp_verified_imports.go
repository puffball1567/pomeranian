package main

const cppVerifiedImportScope = "A // @koichiro comment above import cpp requires fresh memory-borrow verification of a self-contained leaf header. The stateful C++ free-function profile takes one fixed integer/boolean array as a const pointer/count, optional integer/boolean value arguments and a scalar result. Native argument permutations apply after pointer/count expansion; exact signature/noexcept checks cover the resulting native call. Both Koichiro diagnostics/fully adopted verified memory coverage and an implementation-seen verified inline @borrows contract must match. Binding-specific process-local authorization and frozen emitted header snapshots prevent missing checks, JSON proof replay, changed bindings and later root-header substitution. Source imports, aliases, CLI and separate C++/C exports execute against handwritten Go results."
const cppVerifiedImportRemaining = "General/class/owner contracts, multiple buffers, mutable/escaping/reference results, templates and namespace/overload discovery; configured C++ effects/protocols/manual blocks, cross-target verification and full dependency/toolchain/link evidence. The conservative inline-function leaf envelope excludes persistent/global storage, unsupported low-level casts, macros, contextual reserved identifiers, local includes and unsupported standard includes. A verified borrow is not a bounds/numeric/whole-library proof. Serialized KIR preserves the requirement but must be freshly verified before emission; saved JSON evidence is not authority. Ordinary unannotated native imports remain explicitly trusted."

func cppVerifiedImportEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/verified_import_test.go", "TestCPPFrontendVerifiedImportDifferential"},
		{"internal/cppfrontendtest/verified_import_test.go", "TestCPPFrontendVerifiedImportSyntaxMemory"},
		{"internal/cppfrontendtest/verified_import_integration_test.go", "TestCPPFrontendVerifiedImportModulesAndCLI"},
		{"internal/cppfrontendtest/verified_import_integration_test.go", "TestCPPFrontendVerifiedImportLibrary"},
		{"internal/cppfrontendtest/verified_import_validation_test.go", "TestCPPFrontendVerifiedImportRejections"},
		{"internal/cppfrontendtest/verified_import_scalars_test.go", "TestCPPFrontendVerifiedImportScalarArgumentsDifferential"},
		{"internal/cppfrontendtest/verified_import_scalars_test.go", "TestCPPFrontendVerifiedImportScalarArgumentsCompilerMemory"},
		{"internal/cppfrontendtest/verified_import_scalars_integration_test.go", "TestCPPFrontendVerifiedImportScalarArgumentsModulesAndCLI"},
		{"internal/cppfrontendtest/verified_import_scalars_integration_test.go", "TestCPPFrontendVerifiedImportScalarArgumentsLibrary"},
		{"internal/cppfrontendtest/verified_import_scalars_validation_test.go", "TestCPPFrontendVerifiedImportScalarArgumentsRejections"},
	}
}
func cppVerifiedContractsCapability() backendCapability {
	row := pendingBackend("cpp-verified-contracts", "Import annotations and koichiro-verified safety contracts with explicit trust boundaries.")
	row.Status = syntaxPartial
	row.Scope, row.Remaining = cppVerifiedImportScope, cppVerifiedImportRemaining
	row.Implementation = []string{"kir/cpp_borrow_proof.go", "kir/cpp_borrow_verify.go", "kir/cpp_borrow_runner.go", "kir/cpp_borrow_signature.go", "kir/cpp_borrow_headers.go", "kir/ir.go", "kir/emit_cpp.go", "kir/foreign_cpp.go", "kir/validate.go"}
	row.Evidence = append([]backendEvidence{
		{"kir/cpp_borrow_test.go", "TestCPPBorrowProofBinding"},
		{"kir/cpp_borrow_test.go", "TestCPPBorrowReportsFailClosed"},
		{"kir/cpp_borrow_test.go", "TestCPPBorrowLeafSnapshot"},
		{"kir/cpp_borrow_test.go", "TestCPPBorrowReportLimits"},
		{"kir/cpp_borrow_verify_test.go", "TestCPPBorrowActualVerifier"},
		{"kir/cpp_borrow_signature_test.go", "TestCPPBorrowScalarArgumentsProfile"},
		{"kir/cpp_borrow_signature_test.go", "TestCPPBorrowScalarArgumentsActualVerifier"},
		{"kir/cpp_borrow_signature_matrix_test.go", "TestCPPBorrowScalarSignatureMatrix"},
	}, cppVerifiedImportEvidence()...)
	return row
}
func connectCPPSourceVerifiedImports(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "cpp-verified-contracts" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
			rows[i].Scope, rows[i].Remaining = cppVerifiedImportScope, cppVerifiedImportRemaining
			rows[i].Implementation = []string{"frontend/cpp/lexer.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/syntax.hpp", "frontend/cpp/lower.cpp", "internal/sourcecompiler/driver.go", "internal/sourcecli/cli.go"}
			rows[i].Evidence = cppVerifiedImportEvidence()
		}
	}
}
