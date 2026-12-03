package main

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	defaultUpstreamProductLabel = "OnsenTamago"
	upstreamContractDigest      = "fb4d680db344a3ef46363489bd1b65e9d12d972ecb9ba0520f74c84cf6f959e9"
)

type upstreamContractAlignment struct {
	Index        int          `json:"index"`
	Status       syntaxStatus `json:"status"`
	CurrentScope string       `json:"currentScope"`
}

// Indices refer to the upstream implementedGoCompatibilityContracts list.
// A row is supported only after the complete upstream contract has a direct
// Go-to-Nim differential gate. Partial means that at least one named part of
// the contract is implemented, but the full upstream behavior is not yet met.
var upstreamAlignmentCatalog = []upstreamContractAlignment{
	{0, syntaxPartial, "values, arithmetic, control flow, globals, arrays, byte slices, scalar maps, and direct methods; interfaces remain"},
	{1, syntaxPartial, "same-module packages and direct calls; function-valued arrows remain"},
	{2, syntaxUnsupported, "classes, constructors, visibility, and static methods are not mapped"},
	{3, syntaxUnsupported, "interface polymorphism is not mapped"},
	{4, syntaxSupported, "duplicate private dependency types and methods are isolated across same-module imports; stable generated link names and Go/Nim equality are directly gated"},
	{5, syntaxPartial, "make, new, string/container len, cap, delete, clear, byte-element/slice-spread/string-spread append, and overlap-safe byte-slice copy including raw-byte string sources are mapped"},
	{6, syntaxPartial, "byte-slice/map clear, including local defined collection types, plus min/max over fixed-width numbers, strings, and defined integer types, including NaN, signed zero, and evaluation order; broader element types and imported named collections remain"},
	{7, syntaxSupported, "package and directly bound noncapturing local functions shadow built-in names; they have direct Go/Nim equality and environment-free Nim lowering gates"},
	{8, syntaxPartial, "fixed-array and byte-slice literals, array value copy/comparison, and imports; standard-library producers and fixed-array map keys remain"},
	{9, syntaxPartial, "raw-byte string indexing/slicing plus two- and three-index byte slicing and aliasing; general element slices remain"},
	{10, syntaxPartial, "byte-slice to fixed-array value copy and ARC-backed pointer view, including zero length, named source/target types, alias/copy behavior, nil identity, and short-slice panic; general element slices remain"},
	{11, syntaxPartial, "exact UTF-8 string range, fixed-array snapshots, live byte-slice and byte-backed pointer-array range, and read-only scalar-map range with := and = variables; exposed indexes and broader element slices remain"},
	{12, syntaxSupported, "fixed-width and named-type bitwise/shift operations, signed and oversized shifts, and dynamic negative-shift failure are directly gated"},
	{13, syntaxSupported, "all compound operators, increment/decrement, single target evaluation, named types, and integer division panic are directly gated"},
	{14, syntaxPartial, "mapped nil values and loop flow; capture and full nullable analysis remain"},
	{15, syntaxUnsupported, "constructor definite initialization across switch/select is not mapped"},
	{16, syntaxUnsupported, "Result and error propagation contracts are not mapped"},
	{17, syntaxSupported, "scalar, fixed-array, nil-pointer, and reference-identity switches plus evaluation order, default, break, and fallthrough are directly Go/Nim gated"},
	{18, syntaxUnsupported, "type switch is not mapped"},
	{19, syntaxUnsupported, "defer, goroutine, capture, and panic contract is not mapped"},
	{20, syntaxUnsupported, "channels are not mapped"},
	{21, syntaxUnsupported, "select is not mapped"},
	{22, syntaxUnsupported, "standard-library mapping and variadics are not implemented"},
	{23, syntaxUnsupported, "callbacks, closures, and function/method values are not mapped"},
	{24, syntaxUnsupported, "Go interface values are not mapped"},
	{25, syntaxUnsupported, "generic functions are not mapped"},
	{26, syntaxUnsupported, "generic named types are not mapped"},
	{27, syntaxUnsupported, "interface assertions are not mapped"},
	{28, syntaxPartial, "named values, pointers, structs, fields, direct methods, variables, and assignments; callbacks remain"},
	{29, syntaxPartial, "multiple results, blank bindings, reassignment, and for initializers; errors remain"},
	{30, syntaxPartial, "anonymous struct values are mapped; closure transport remains"},
	{31, syntaxUnsupported, "external Go modules are outside the current same-module importer"},
	{32, syntaxPartial, "checked same-module import aliases; cross-module graph remains"},
	{33, syntaxPartial, "multiple-result assignment and package globals; upstream linked scenario is not yet gated"},
	{34, syntaxPartial, "same-module qualified types; cross-module graph remains"},
	{35, syntaxUnsupported, "locked project dependency execution is not mapped"},
	{36, syntaxUnsupported, "build tags are rejected"},
	{37, syntaxUnsupported, "cgo is rejected"},
	{38, syntaxUnsupported, "unsafe interop is rejected"},
	{39, syntaxUnsupported, "unsafe built-ins are rejected"},
	{40, syntaxUnsupported, "HTTP/JSON application and standard-library mappings are not implemented"},
	{41, syntaxUnsupported, "nullable class-member analysis is not mapped"},
	{42, syntaxSupported, "fixed-width unsigned boundaries, conversions, wrapping arithmetic, bitwise operations, wide shifts, updates, ordering, overflow rejection, and division panic are directly gated"},
	{43, syntaxUnsupported, "constructor constant-cardinality analysis is not mapped"},
	{44, syntaxUnsupported, "constructor local/global constant binding analysis is not mapped"},
	{45, syntaxUnsupported, "constructor imported constant binding analysis is not mapped"},
	{46, syntaxPartial, "struct value copying and explicit mapped pointers; recursive and interface portions remain"},
	{47, syntaxPartial, "value/pointer receiver direct calls; method values and nil receivers remain"},
	{48, syntaxPartial, "generated Go receiver methods overlap; the complete external receiver contract is not gated"},
	{49, syntaxUnsupported, "inheritance and virtual dispatch are not mapped"},
	{50, syntaxUnsupported, "class downcasts are not mapped"},
	{51, syntaxUnsupported, "protected members and overrides are not mapped"},
	{52, syntaxUnsupported, "public class hierarchy interop is not mapped"},
	{53, syntaxUnsupported, "structured tasks are not mapped"},
	{54, syntaxPartial, "fixed-width/defined integer and local byte/rune-slice-to-string conversions are Go/Nim gated; imported named slices remain"},
	{55, syntaxUnsupported, "HTTP fetch and cancellation mappings are not implemented"},
	{56, syntaxUnsupported, "typed exceptions and finally are not mapped"},
	{57, syntaxPartial, "ordinary static function shape overlaps; Result/public isolation contract remains"},
	{58, syntaxUnsupported, "server-side HTTP routing mappings are not implemented"},
	{59, syntaxUnsupported, "native generic functions are not mapped"},
	{60, syntaxPartial, "non-generic defined scalar and aggregate types; generic and broader collection behavior remains"},
	{61, syntaxUnsupported, "generic structs are not mapped"},
	{62, syntaxUnsupported, "generic interfaces are not mapped"},
	{63, syntaxUnsupported, "generic defined types are not mapped"},
	{64, syntaxPartial, "direct non-generic defined-type methods; method values and broader underlyings remain"},
	{65, syntaxUnsupported, "variadic functions and spread calls are not mapped"},
	{66, syntaxPartial, "labeled break over for, range, and expression switch plus labeled continue over for and range are Go/Nim gated; goto and other labeled statements remain"},
	{67, syntaxUnsupported, "generic comparable constraints are not mapped"},
	{68, syntaxPartial, "scalar map lookup and two-result lowering; generic/imported named-map matrix remains"},
	{69, syntaxPartial, "fallthrough across scalar cases and a middle default is directly gated; the broader native switch matrix remains"},
	{70, syntaxPartial, "signed fixed-width integers and core operators; full update/panic/generic matrix remains"},
	{71, syntaxUnsupported, "machine-width uint is intentionally rejected by the current target profile"},
	{72, syntaxPartial, "fixed-width generated enum shapes cover typed constants, boundaries, conversions, switches, map keys, ordering, value methods, and same-module imported types/constants/methods; default machine-width int, generics, pointer methods, and broader linked-module matrix remain"},
	{73, syntaxUnsupported, "generic reference classes are not mapped"},
	{74, syntaxUnsupported, "recursive defined types through reference-bearing indirection are not mapped"},
	{75, syntaxUnsupported, "generic class static methods are not mapped"},
	{76, syntaxUnsupported, "generic class inheritance and typed hierarchy conversion are not mapped"},
	{77, syntaxUnsupported, "generic class virtual dispatch and explicit override are not mapped"},
	{78, syntaxUnsupported, "generic aliases are not mapped"},
	{79, syntaxUnsupported, "interface type-set constraints and generic operators are not mapped"},
	{80, syntaxUnsupported, "JSON field-name and class hierarchy encoding contracts are not mapped"},
	{81, syntaxUnsupported, "distinct native struct definition conversion and its broader generic, method, and JSON matrix are not directly gated"},
}

type upstreamCompatibilityProgress struct {
	Product             string                      `json:"product"`
	Baseline            string                      `json:"baseline"`
	SnapshotDigest      string                      `json:"snapshotDigest"`
	GoToolchainFamilies []string                    `json:"goToolchainFamilies"`
	ActiveGoToolchain   string                      `json:"activeGoToolchain"`
	Supported           int                         `json:"supported"`
	Partial             int                         `json:"partial"`
	Unsupported         int                         `json:"unsupported"`
	Total               int                         `json:"total"`
	SupportedPercent    float64                     `json:"supportedPercent"`
	ReachPercent        float64                     `json:"implementedReachPercent"`
	RegistryVerified    bool                        `json:"registryVerified"`
	Contracts           []upstreamContractAlignment `json:"contracts"`
}

func collectUpstreamCompatibilityProgress() upstreamCompatibilityProgress {
	result := upstreamCompatibilityProgress{
		Product:             defaultUpstreamProductLabel,
		Baseline:            "implementedGoCompatibilityContracts",
		SnapshotDigest:      upstreamContractDigest,
		GoToolchainFamilies: []string{"1.23", "1.26", "1.27"},
		ActiveGoToolchain:   runtime.Version(),
		Total:               len(upstreamAlignmentCatalog),
		Contracts:           append([]upstreamContractAlignment(nil), upstreamAlignmentCatalog...),
	}
	for _, contract := range upstreamAlignmentCatalog {
		switch contract.Status {
		case syntaxSupported:
			result.Supported++
		case syntaxPartial:
			result.Partial++
		case syntaxUnsupported:
			result.Unsupported++
		}
	}
	result.SupportedPercent = percent(result.Supported, result.Total)
	result.ReachPercent = percent(result.Supported+result.Partial, result.Total)
	return result
}

func verifyUpstreamCompatibilityRegistry(root string) error {
	path := filepath.Join(root, "internal", "compiler", "go_compatibility_coverage_test.go")
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return fmt.Errorf("parse upstream compatibility registry: %w", err)
	}
	var contracts []string
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.VAR {
			continue
		}
		for _, raw := range general.Specs {
			specification := raw.(*ast.ValueSpec)
			if len(specification.Names) != 1 || specification.Names[0].Name != "implementedGoCompatibilityContracts" || len(specification.Values) != 1 {
				continue
			}
			literal, ok := specification.Values[0].(*ast.CompositeLit)
			if !ok {
				return fmt.Errorf("upstream compatibility registry is not a composite literal")
			}
			for _, element := range literal.Elts {
				basic, ok := element.(*ast.BasicLit)
				if !ok || basic.Kind != token.STRING {
					return fmt.Errorf("upstream compatibility registry contains a non-string entry")
				}
				value, err := strconv.Unquote(basic.Value)
				if err != nil {
					return fmt.Errorf("decode upstream compatibility contract: %w", err)
				}
				contracts = append(contracts, value)
			}
		}
	}
	if len(contracts) != len(upstreamAlignmentCatalog) {
		return fmt.Errorf("upstream compatibility registry has %d contracts; aligned snapshot has %d", len(contracts), len(upstreamAlignmentCatalog))
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(contracts, "\n")+"\n")))
	if digest != upstreamContractDigest {
		return fmt.Errorf("upstream compatibility registry digest is %s; aligned snapshot expects %s", digest, upstreamContractDigest)
	}
	return nil
}
