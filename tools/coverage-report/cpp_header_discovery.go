package main

const cppHeaderDiscoveryScope = " Clang declaration discovery generates existing import catalogs from explicit symbol selections and reviewed trust/effect/noescape promises. Namespaced free functions, typedef/using aliases, exact target-native scalar types, void results, explicit overload selection, noexcept and already declared C linkage connect to source imports, native execution and separate library clients. Scalar const-reference inputs require an explicit non-retention promise. Signature discovery never invents ownership, purity or Koichiro verification. General class layouts/inheritance, pointers, arbitrary templates, general exception specifications and mixed-linkage headers remain excluded."
const cppFloatingBindingScope = " Native scalar float32/float64 catalog declarations pass through the frontend prelude, preserving concrete parameter/result types. Discovered native identity calls preserve binary32/binary64 bits, including NaN payloads and signed zero, against Go under Clang/GCC and native memory checks; this does not add general floating formatting, foreign layouts or verified float-borrow contracts."

func cppHeaderDiscoveryEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/header_discovery_test.go", "TestCPPFrontendHeaderDiscovery"},
		{"internal/cppfrontendtest/header_discovery_library_test.go", "TestCPPFrontendHeaderDiscoveryLibrary"},
		{"internal/cppfrontendtest/header_discovery_cli_test.go", "TestCPPFrontendHeaderDiscoveryCLI"},
	}
}

func connectCPPSourceHeaderDiscovery(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "floating-point" {
			rows[i].Scope += cppFloatingBindingScope
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/prelude.go")
			rows[i].Evidence = append(rows[i].Evidence, cppHeaderDiscoveryEvidence()...)
		}
		if rows[i].ID != "cpp-foreign-functions" {
			continue
		}
		rows[i].Scope += cppHeaderDiscoveryScope
		rows[i].Remaining = "General class layouts/inheritance, general owner signatures, pointer/template discovery, exception mapping, dependency/build configuration and reusable verified ownership/effect contracts; signature discovery does not establish safety."
		rows[i].Evidence = append(rows[i].Evidence, cppHeaderDiscoveryEvidence()...)
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/prelude.go", "internal/cppbindings/discovery_clang.go", "internal/cppbindings/discovery_generate.go", "internal/bindingcli/cli.go", "tools/pomeranian-bindings/main.go")
	}
}
