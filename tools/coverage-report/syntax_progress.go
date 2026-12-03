package main

type syntaxStatus string

const (
	syntaxSupported   syntaxStatus = "supported"
	syntaxPartial     syntaxStatus = "partial"
	syntaxUnsupported syntaxStatus = "unsupported"
)

type syntaxCapability struct {
	ID       string       `json:"id"`
	Category string       `json:"category"`
	Status   syntaxStatus `json:"status"`
	Scope    string       `json:"scope"`
}

// go123SyntaxCatalog is the fixed denominator for project progress reporting.
// Its rows follow the declaration, type, expression, and statement capability
// families in the Go 1.23 language specification. Rows deliberately stay at a
// similar granularity so implemented operator spellings cannot outweigh a
// large unsupported family such as interfaces or channels.
var go123SyntaxCatalog = []syntaxCapability{
	{ID: "package-clause", Category: "declaration", Status: syntaxSupported, Scope: "one package clause per source file"},
	{ID: "import-declarations", Category: "declaration", Status: syntaxPartial, Scope: "same-module imports only"},
	{ID: "constant-declarations", Category: "declaration", Status: syntaxPartial, Scope: "accepted scalar constant expressions"},
	{ID: "variable-declarations", Category: "declaration", Status: syntaxPartial, Scope: "accepted value types; package initializers must be constant"},
	{ID: "type-definitions", Category: "declaration", Status: syntaxPartial, Scope: "accepted scalar and aggregate types"},
	{ID: "type-aliases", Category: "declaration", Status: syntaxPartial, Scope: "aliases of accepted types"},
	{ID: "function-declarations", Category: "declaration", Status: syntaxPartial, Scope: "direct functions over accepted types"},
	{ID: "method-declarations", Category: "declaration", Status: syntaxPartial, Scope: "direct methods over accepted receiver and value types"},
	{ID: "init-functions", Category: "declaration", Status: syntaxSupported, Scope: "package initialization order is lowered"},
	{ID: "generic-declarations", Category: "declaration", Status: syntaxUnsupported, Scope: "type parameters are rejected"},
	{ID: "variadic-parameters", Category: "declaration", Status: syntaxUnsupported, Scope: "variadic declarations and calls are rejected"},

	{ID: "boolean-type", Category: "type", Status: syntaxSupported, Scope: "bool"},
	{ID: "fixed-width-integer-types", Category: "type", Status: syntaxSupported, Scope: "int8..int64, uint8..uint64, and byte"},
	{ID: "machine-width-integer-types", Category: "type", Status: syntaxUnsupported, Scope: "int, uint, and uintptr are rejected"},
	{ID: "floating-point-types", Category: "type", Status: syntaxSupported, Scope: "float32 and float64"},
	{ID: "complex-types", Category: "type", Status: syntaxUnsupported, Scope: "complex64 and complex128 are rejected"},
	{ID: "string-type", Category: "type", Status: syntaxSupported, Scope: "string values"},
	{ID: "array-types", Category: "type", Status: syntaxPartial, Scope: "fixed arrays of accepted value types"},
	{ID: "slice-types", Category: "type", Status: syntaxPartial, Scope: "P1 byte slices plus hosted rune slices"},
	{ID: "struct-types", Category: "type", Status: syntaxPartial, Scope: "accepted fields; embedding and tags are rejected"},
	{ID: "pointer-types", Category: "type", Status: syntaxPartial, Scope: "P1 named structs with explicit ownership metadata"},
	{ID: "map-types", Category: "type", Status: syntaxPartial, Scope: "P1 scalar or recursively fixed-array keys with scalar values"},
	{ID: "function-types", Category: "type", Status: syntaxUnsupported, Scope: "function values are rejected"},
	{ID: "interface-types", Category: "type", Status: syntaxUnsupported, Scope: "interfaces are rejected"},
	{ID: "channel-types", Category: "type", Status: syntaxUnsupported, Scope: "channels are rejected"},
	{ID: "named-types", Category: "type", Status: syntaxPartial, Scope: "named accepted scalar and aggregate types"},
	{ID: "type-parameters-and-constraints", Category: "type", Status: syntaxUnsupported, Scope: "generics are rejected"},
	{ID: "multiple-result-signatures", Category: "type", Status: syntaxSupported, Scope: "multiple and named results over accepted types"},

	{ID: "integer-literals", Category: "expression", Status: syntaxSupported, Scope: "integer literals representable by accepted types"},
	{ID: "floating-point-literals", Category: "expression", Status: syntaxSupported, Scope: "floating literals representable by accepted types"},
	{ID: "imaginary-literals", Category: "expression", Status: syntaxUnsupported, Scope: "complex values are rejected"},
	{ID: "rune-literals", Category: "expression", Status: syntaxSupported, Scope: "validated Go rune literals lower to exact integer constants, including escapes and non-ASCII Unicode scalar values"},
	{ID: "string-literals", Category: "expression", Status: syntaxSupported, Scope: "interpreted and raw strings after Go parsing"},
	{ID: "boolean-literals", Category: "expression", Status: syntaxSupported, Scope: "true and false"},
	{ID: "nil-value", Category: "expression", Status: syntaxPartial, Scope: "P1 byte slices, bounded maps, and mapped pointers"},
	{ID: "identifiers", Category: "expression", Status: syntaxSupported, Scope: "declared objects in the accepted profile"},
	{ID: "qualified-identifiers", Category: "expression", Status: syntaxPartial, Scope: "same-module imported declarations"},
	{ID: "parenthesized-expressions", Category: "expression", Status: syntaxSupported, Scope: "parentheses preserve Go evaluation"},
	{ID: "selectors", Category: "expression", Status: syntaxPartial, Scope: "accepted fields, imported declarations, and direct methods"},
	{ID: "index-expressions", Category: "expression", Status: syntaxPartial, Scope: "accepted arrays, strings as raw bytes, byte slices, and bounded maps"},
	{ID: "slice-expressions", Category: "expression", Status: syntaxPartial, Scope: "two-index string slicing plus two- and three-index P1 byte slicing"},
	{ID: "type-assertions", Category: "expression", Status: syntaxUnsupported, Scope: "interfaces are rejected"},
	{ID: "direct-function-calls", Category: "expression", Status: syntaxPartial, Scope: "declared accepted functions and checked imports"},
	{ID: "direct-method-calls", Category: "expression", Status: syntaxPartial, Scope: "declared accepted methods"},
	{ID: "function-and-method-values", Category: "expression", Status: syntaxPartial, Scope: "directly bound noncapturing local function literals; other indirect calls and method expressions are rejected"},
	{ID: "conversions", Category: "expression", Status: syntaxPartial, Scope: "explicit accepted scalar conversions plus Go-compatible fixed-width integer, byte-slice, and rune-slice to string conversion; broader collections remain"},
	{ID: "composite-literals", Category: "expression", Status: syntaxPartial, Scope: "fixed arrays plus byte slices with positional, keyed, implicit-index, empty, and zero-filled forms; other literal types are rejected"},
	{ID: "function-literals-and-closures", Category: "expression", Status: syntaxPartial, Scope: "directly bound noncapturing local function literals lower to environment-free Nim nimcall procs; captures are rejected"},
	{ID: "generic-instantiation", Category: "expression", Status: syntaxUnsupported, Scope: "generics are rejected"},
	{ID: "unary-plus-and-minus", Category: "expression", Status: syntaxSupported, Scope: "accepted numeric types"},
	{ID: "logical-not", Category: "expression", Status: syntaxSupported, Scope: "boolean operands"},
	{ID: "bitwise-complement", Category: "expression", Status: syntaxSupported, Scope: "accepted integer types"},
	{ID: "address-taking", Category: "expression", Status: syntaxUnsupported, Scope: "arbitrary address taking is rejected"},
	{ID: "pointer-dereference", Category: "expression", Status: syntaxUnsupported, Scope: "explicit dereference is rejected; mapped field access is lowered separately"},
	{ID: "channel-receive", Category: "expression", Status: syntaxUnsupported, Scope: "channels are rejected"},
	{ID: "arithmetic-operators", Category: "expression", Status: syntaxPartial, Scope: "operators over accepted numeric and string types"},
	{ID: "comparison-operators", Category: "expression", Status: syntaxPartial, Scope: "comparisons over accepted comparable types"},
	{ID: "logical-operators", Category: "expression", Status: syntaxSupported, Scope: "short-circuit boolean operators"},
	{ID: "bitwise-operators", Category: "expression", Status: syntaxPartial, Scope: "accepted fixed-width integer types"},
	{ID: "shift-operators", Category: "expression", Status: syntaxPartial, Scope: "accepted fixed-width integer operands with checked lowering"},
	{ID: "container-and-memory-builtins", Category: "expression", Status: syntaxPartial, Scope: "new, make, len, cap, delete, clear, overlap-safe copy, and byte-slice element/slice-spread/string-spread append for mapped P1 types"},
	{ID: "other-predeclared-functions", Category: "expression", Status: syntaxPartial, Scope: "min and max over accepted ordered types; close, complex, real, imag, panic, recover, print, and println remain outside the profile"},
	{ID: "iota", Category: "expression", Status: syntaxSupported, Scope: "constant-declaration values are resolved by Go type checking and emitted as exact typed constants, including implicit repetition and declaration-local reset"},

	{ID: "local-declaration-statements", Category: "statement", Status: syntaxPartial, Scope: "local variables of accepted types"},
	{ID: "empty-statements", Category: "statement", Status: syntaxSupported, Scope: "accepted by Go parsing and lowering"},
	{ID: "blocks", Category: "statement", Status: syntaxSupported, Scope: "nested statement lists"},
	{ID: "call-expression-statements", Category: "statement", Status: syntaxPartial, Scope: "direct accepted function and method calls"},
	{ID: "send-statements", Category: "statement", Status: syntaxUnsupported, Scope: "channels are rejected"},
	{ID: "increment-and-decrement", Category: "statement", Status: syntaxSupported, Scope: "accepted scalar lvalues with single target evaluation"},
	{ID: "simple-assignment", Category: "statement", Status: syntaxPartial, Scope: "accepted lvalues and value types"},
	{ID: "compound-assignment", Category: "statement", Status: syntaxSupported, Scope: "compound operators over accepted scalar lvalues"},
	{ID: "multiple-assignment", Category: "statement", Status: syntaxSupported, Scope: "Go evaluation order and tuple results are preserved"},
	{ID: "short-variable-declarations", Category: "statement", Status: syntaxSupported, Scope: "accepted inferred value types"},
	{ID: "return-statements", Category: "statement", Status: syntaxPartial, Scope: "accepted zero, single, multiple, and named results"},
	{ID: "if-statements", Category: "statement", Status: syntaxSupported, Scope: "including initializer and else paths"},
	{ID: "expression-switches", Category: "statement", Status: syntaxPartial, Scope: "accepted comparable P0/P1 values, initializer, expressionless form, ordered cases, break, and fallthrough; unsupported value forms remain"},
	{ID: "type-switches", Category: "statement", Status: syntaxUnsupported, Scope: "interfaces and type switches are rejected"},
	{ID: "for-statements", Category: "statement", Status: syntaxPartial, Scope: "accepted for clauses and conditions; strict targets additionally require provable bounds"},
	{ID: "range-statements", Category: "statement", Status: syntaxPartial, Scope: "strings, fixed arrays, byte slices, byte-slice-backed array pointers, and read-only P1 bounded maps with := or = identifier variables; exposed indexes and broader element slices remain unsupported"},
	{ID: "go-statements", Category: "statement", Status: syntaxUnsupported, Scope: "goroutines are reserved for P2 adapters"},
	{ID: "defer-statements", Category: "statement", Status: syntaxUnsupported, Scope: "defer is rejected"},
	{ID: "select-statements", Category: "statement", Status: syntaxUnsupported, Scope: "channels and select are reserved for P2 adapters"},
	{ID: "break-statements", Category: "statement", Status: syntaxSupported, Scope: "loop break"},
	{ID: "continue-statements", Category: "statement", Status: syntaxSupported, Scope: "unlabeled and labeled loop continue with correct post execution"},
	{ID: "goto-statements", Category: "statement", Status: syntaxUnsupported, Scope: "goto is rejected"},
	{ID: "fallthrough-statements", Category: "statement", Status: syntaxSupported, Scope: "lexical next-clause transfer in accepted expression switches"},
	{ID: "labeled-statements", Category: "statement", Status: syntaxPartial, Scope: "labeled break and continue targeting enclosing loops plus labeled break targeting expression switches are supported; goto and other labeled statements remain rejected"},
}

type syntaxCategoryProgress struct {
	Category    string  `json:"category"`
	Supported   int     `json:"supported"`
	Partial     int     `json:"partial"`
	Unsupported int     `json:"unsupported"`
	Total       int     `json:"total"`
	Reach       float64 `json:"implementedReachPercent"`
}

type syntaxProgress struct {
	Baseline         string                   `json:"baseline"`
	Denominator      string                   `json:"denominator"`
	Supported        int                      `json:"supported"`
	Partial          int                      `json:"partial"`
	Unsupported      int                      `json:"unsupported"`
	Total            int                      `json:"total"`
	SupportedPercent float64                  `json:"supportedPercent"`
	ReachPercent     float64                  `json:"implementedReachPercent"`
	Categories       []syntaxCategoryProgress `json:"categories"`
	Capabilities     []syntaxCapability       `json:"capabilities"`
}

func collectSyntaxProgress() syntaxProgress {
	result := syntaxProgress{
		Baseline:     "Go 1.23 language specification",
		Denominator:  "87 project-versioned declaration, type, expression, and statement capability families",
		Capabilities: append([]syntaxCapability(nil), go123SyntaxCatalog...),
	}
	categoryOrder := []string{"declaration", "type", "expression", "statement"}
	byCategory := make(map[string]int)
	for _, name := range categoryOrder {
		result.Categories = append(result.Categories, syntaxCategoryProgress{Category: name})
		byCategory[name] = len(result.Categories) - 1
	}
	for _, capability := range go123SyntaxCatalog {
		category := &result.Categories[byCategory[capability.Category]]
		category.Total++
		result.Total++
		switch capability.Status {
		case syntaxSupported:
			category.Supported++
			result.Supported++
		case syntaxPartial:
			category.Partial++
			result.Partial++
		case syntaxUnsupported:
			category.Unsupported++
			result.Unsupported++
		}
	}
	for index := range result.Categories {
		category := &result.Categories[index]
		category.Reach = percent(category.Supported+category.Partial, category.Total)
	}
	result.SupportedPercent = percent(result.Supported, result.Total)
	result.ReachPercent = percent(result.Supported+result.Partial, result.Total)
	return result
}

func percent(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) * 100 / float64(denominator)
}
