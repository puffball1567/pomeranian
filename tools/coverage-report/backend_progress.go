package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// Version the planned denominator, not the number of successful test inputs.
// Changing goals/IDs requires an explicit catalog revision and documentation.
// Version 2 updates the checker brand in the verified import goal.
const backendCatalogVersion = 2

type backendEvidence struct {
	Path string `json:"path"`
	Test string `json:"test"`
}

type backendCapability struct {
	ID             string            `json:"id"`
	Goal           string            `json:"goal"`
	Status         syntaxStatus      `json:"status"`
	Scope          string            `json:"currentScope"`
	Remaining      string            `json:"remaining"`
	SourceStatus   syntaxStatus      `json:"frontendConnection"`
	Implementation []string          `json:"implementation"`
	Evidence       []backendEvidence `json:"evidence"`
}

type backendTargetProgress struct {
	Target           string              `json:"target"`
	CommonTotal      int                 `json:"commonTotal"`
	Total            int                 `json:"total"`
	Supported        int                 `json:"supported"`
	Partial          int                 `json:"partial"`
	Unsupported      int                 `json:"unsupported"`
	SupportedPercent float64             `json:"supportedPercent"`
	ReachPercent     float64             `json:"reachPercent"`
	Capabilities     []backendCapability `json:"capabilities"`
}

type backendProgress struct {
	CatalogVersion int                     `json:"catalogVersion"`
	Metric         string                  `json:"metric"`
	EvidencePolicy string                  `json:"evidencePolicy"`
	Targets        []backendTargetProgress `json:"targets"`
}

func pendingBackend(id, goal string) backendCapability {
	return backendCapability{ID: id, Goal: goal, Status: syntaxUnsupported,
		Scope: "Not connected in this KIR path.", Remaining: goal,
		SourceStatus: syntaxUnsupported}
}

func bridgeEvidence(test string) backendEvidence {
	return backendEvidence{"integration/kinmokusei/bridge_test.go", test}
}

func kirEvidence(test string) backendEvidence {
	return backendEvidence{"kir/emit_test.go", test}
}

func implementedBackend(id, goal string, status syntaxStatus, scope, remaining string, source syntaxStatus, evidence ...backendEvidence) backendCapability {
	return backendCapability{ID: id, Goal: goal, Status: status, Scope: scope, Remaining: remaining,
		SourceStatus: source, Implementation: []string{"kir/validate.go", "kir/emit.go", "kir/emit_cpp.go"}, Evidence: evidence}
}

// These are planned semantic families, not the full syntax of either host
// language. Common goals stay identical on both targets; target extensions
// describe intentional platform differences, not missing Go C++ syntax.
func commonBackendCatalog() []backendCapability {
	native := bridgeEvidence("TestSourceBridgeNativeDifferential")
	updates := bridgeEvidence("TestSourceBridgeUpdateDifferential")
	constants := bridgeEvidence("TestSourceBridgeConstantDifferential")
	forLoops := implementedBackend("for-loops", "Three-clause for loops with initializer scope and post execution on continue.", syntaxPartial,
		"Direct frontend scalar for clauses normalize to scoped KIR while; omitted clauses, nearest-loop continue posts and break/return exits are tested.",
		"General aggregate/owner loop values, checked-Go source connection and guaranteed-return analysis.", syntaxPartial,
		bridgeEvidence("TestSourceBridgeForDifferential"), bridgeEvidence("TestSourceBridgeCallDifferential"), backendEvidence{"integration/kinmokusei/for_test.go", "TestBridgeForPostEdges"}, backendEvidence{"integration/kinmokusei/for_test.go", "TestBridgeForBoundaries"})
	forLoops.Implementation = append(forLoops.Implementation, "integration/kinmokusei/bridge.go", "integration/kinmokusei/for.go")
	arrays := implementedBackend("arrays", "Fixed arrays, construction, indexing, mutation and value copying.", syntaxPartial,
		"Direct frontend recursive fixed arrays with scalar or structural-record value leaves: literals, checked multi-level reads/stores, subarray replacement, 11 compound updates and increment/decrement on eight integer leaves, value copies, parameters/results, equality, range snapshots and len/cap; KIR zero initialization.",
		"Owned/reference leaves, source zero declarations, general addressable bases, C ABI layouts, copy/stack budgets and checked-Go source connection.", syntaxPartial,
		backendEvidence{"integration/kinmokusei/array_test.go", "TestSourceBridgeArrayDifferential"}, backendEvidence{"integration/kinmokusei/array_test.go", "TestSourceBridgeArrayFailures"}, backendEvidence{"integration/kinmokusei/array_test.go", "TestBridgeArrayBoundaries"}, backendEvidence{"kir/array_test.go", "TestArrayRoundtripAndZeroInitialization"}, backendEvidence{"kir/array_test.go", "TestArrayValidationBoundaries"}, backendEvidence{"kir/array_foreign_test.go", "TestArrayForeignDifferential"}, backendEvidence{"integration/kinmokusei/array_update_test.go", "TestSourceBridgeArrayUpdateDifferential"}, backendEvidence{"integration/kinmokusei/array_update_test.go", "TestSourceBridgeArrayUpdateFailures"}, backendEvidence{"kir/array_update_foreign_test.go", "TestArrayUpdateForeignDifferential"}, backendEvidence{"kir/array_update_failure_test.go", "TestArrayUpdateFailureEvaluationOrder"}, backendEvidence{"kir/array_update_test.go", "TestArrayUpdateValidationBoundaries"})
	arrays.Implementation = append(arrays.Implementation, "kir/array.go", "kir/array_validate.go", "kir/array_emit.go", "kir/array_update_emit.go", "integration/kinmokusei/array.go", "integration/kinmokusei/array_range.go")
	arrays.Implementation = append(arrays.Implementation, "kir/array_path.go", "kir/array_path_emit.go", "integration/kinmokusei/array_write.go")
	arrays.Evidence = append(arrays.Evidence, backendEvidence{"integration/kinmokusei/nested_array_test.go", "TestSourceBridgeNestedArrayDifferential"}, backendEvidence{"integration/kinmokusei/nested_array_test.go", "TestSourceBridgeNestedArrayFailures"}, backendEvidence{"kir/nested_array_test.go", "TestNestedArrayWriteValidation"}, backendEvidence{"kir/nested_array_failure_test.go", "TestNestedArrayFailureEvaluationOrder"})
	aggregates := implementedBackend("aggregates", "Struct/class value layouts, fields, construction and mutation.", syntaxPartial,
		"Structural value records with scalar/array/record leaves; checked source literals, named props, nested field reads/writes, integer updates, copies and function parameters/results. KIR zero initialization/equality; ordered construction and native scalar-effect composition.",
		"Nominal structs/classes, managed/reference fields, pointer-based address paths, source record equality and foreign/C ABI layouts.", syntaxPartial,
		backendEvidence{"integration/kinmokusei/record_test.go", "TestSourceBridgeRecordDifferential"}, backendEvidence{"integration/kinmokusei/record_test.go", "TestSourceBridgeRecordFailures"}, backendEvidence{"integration/kinmokusei/record_test.go", "TestBridgeRecordBoundaries"}, backendEvidence{"kir/record_test.go", "TestRecordValueExecution"}, backendEvidence{"kir/record_test.go", "TestRecordValidationBoundaries"}, backendEvidence{"kir/record_foreign_test.go", "TestRecordForeignSequencing"}, backendEvidence{"integration/kinmokusei/cmd/bridge/main_test.go", "TestRecordExecutableCLI"})
	aggregates.Implementation = append(aggregates.Implementation, "kir/record.go", "kir/record_validate.go", "kir/record_emit.go", "integration/kinmokusei/record.go")
	pathEvidence := []backendEvidence{
		{"integration/kinmokusei/value_path_test.go", "TestSourceBridgeValuePathDifferential"},
		{"integration/kinmokusei/value_path_test.go", "TestSourceBridgeValuePathFailures"},
		{"integration/kinmokusei/value_path_test.go", "TestBridgeValuePathBoundaries"},
		{"kir/value_path_test.go", "TestValuePathValidation"},
		{"kir/value_path_test.go", "TestValuePathSafetyTraversal"},
		{"kir/value_path_foreign_test.go", "TestValuePathForeignDifferential"},
		{"kir/value_path_failure_test.go", "TestValuePathFailureEvaluationOrder"},
		{"integration/kinmokusei/cmd/bridge/main_test.go", "TestValuePathExecutableCLI"},
	}
	for _, capability := range []*backendCapability{&arrays, &aggregates} {
		capability.Scope += " Identifier-rooted mixed record/array reads, writes and integer updates retain once-only selector/RHS evaluation, including pre-trap ordering and for posts."
		capability.Evidence = append(capability.Evidence, pathEvidence...)
		capability.Implementation = append(capability.Implementation, "kir/value_path.go", "kir/value_path_validate.go", "kir/value_path_emit.go", "integration/kinmokusei/value_path.go")
	}
	namedTypes := implementedBackend("named-types", "Named types and aliases with preserved identity and conversion rules.", syntaxPartial,
		"Transparent value aliases, including generic/chained record props, fixed arrays and capture-free callbacks, resolve checked declarations and expanded type metadata; identity value conversions and inference through alias shapes are connected.",
		"Defined aggregate/generic types, structs/classes, recursive/reference aliases and preserved nominal identity in external KIR/backend APIs.", syntaxPartial,
		backendEvidence{"integration/kinmokusei/record_test.go", "TestSourceBridgeRecordDifferential"}, backendEvidence{"integration/kinmokusei/record_test.go", "TestBridgeRecordRelocation"}, backendEvidence{"integration/kinmokusei/record_test.go", "TestBridgeRecordBoundaries"})
	namedTypes.Implementation = append(namedTypes.Implementation, "integration/kinmokusei/types.go", "integration/kinmokusei/bridge.go")
	namedTypes.Implementation = append(namedTypes.Implementation, "integration/kinmokusei/generic_alias.go")
	namedTypes.Evidence = append(namedTypes.Evidence, backendEvidence{"integration/kinmokusei/generic_alias_test.go", "TestSourceBridgeGenericAliasDifferential"}, backendEvidence{"integration/kinmokusei/generic_alias_validation_test.go", "TestBridgeGenericAliasMetadata"}, backendEvidence{"integration/kinmokusei/cmd/bridge/typed_props_test.go", "TestTypedPropsExecutableCLI"})
	namedTypes.Scope += " Fixed-width source enums keep checked nominal assignment/conversion rules and lower to exact integer representations: members, constants, switches, numeric operations, relative imports, aggregates, callbacks and generic value composition. No runtime enum wrapper or membership check."
	namedTypes.Implementation = append(namedTypes.Implementation, "integration/kinmokusei/enum.go", "integration/kinmokusei/generic_inference.go", "integration/kinmokusei/range.go")
	namedTypes.Evidence = append(namedTypes.Evidence, backendEvidence{"integration/kinmokusei/enum_test.go", "TestSourceBridgeEnumDifferential"}, backendEvidence{"integration/kinmokusei/enum_test.go", "TestSourceBridgeEnumFailures"}, backendEvidence{"integration/kinmokusei/enum_validation_test.go", "TestBridgeEnumBoundaries"}, backendEvidence{"integration/kinmokusei/enum_validation_test.go", "TestBridgeEnumIdentity"}, backendEvidence{"integration/kinmokusei/enum_validation_test.go", "TestBridgeEnumMetadata"}, backendEvidence{"integration/kinmokusei/cmd/bridge/enum_test.go", "TestEnumExecutableCLI"})
	namedTypes.Scope += " Nongeneric distinct fixed-width integer/boolean types, chained bases and aliases use the same closed-world value path; direct scalar value-receiver methods dispatch by checked declaration identity."
	namedTypes.Implementation = append(namedTypes.Implementation, "integration/kinmokusei/defined_type.go", "integration/kinmokusei/method.go")
	methods := implementedBackend("methods", "Methods, receiver behavior and method values across supported data types.", syntaxPartial,
		"Direct external nongeneric value-receiver calls on source enums and distinct fixed-width integer/boolean types; exact scalar copies, private helper dispatch, recursion/chaining, aggregate and capture-free callback arguments/results, relative-module visibility and generic body composition.",
		"Pointer/aggregate/generic receivers, bound method values/captured receivers, dynamic interfaces/dispatch and public native method-set APIs.", syntaxPartial,
		backendEvidence{"integration/kinmokusei/method_test.go", "TestSourceBridgeMethodDifferential"}, backendEvidence{"integration/kinmokusei/method_test.go", "TestSourceBridgeMethodFailures"}, backendEvidence{"integration/kinmokusei/method_validation_test.go", "TestBridgeMethodBoundaries"}, backendEvidence{"integration/kinmokusei/method_validation_test.go", "TestBridgeMethodIdentity"}, backendEvidence{"integration/kinmokusei/method_validation_test.go", "TestBridgeMethodMetadata"}, backendEvidence{"integration/kinmokusei/cmd/bridge/method_test.go", "TestMethodExecutableCLI"})
	methods.Implementation = append(methods.Implementation, "integration/kinmokusei/method.go", "integration/kinmokusei/defined_type.go", "integration/kinmokusei/bridge.go", "integration/kinmokusei/expression.go")
	namedTypes.Evidence = append(namedTypes.Evidence, methods.Evidence...)
	functionValues := implementedBackend("closures-function-values", "First-class function values, indirect calls, closures and capture lifetime.", syntaxPartial,
		"Capture-free checked function/arrow references, anonymous arrows, callback parameters/results, higher-order calls and mutable local function slots; concrete scalar/record/array or void signatures; allocation-free C++ function pointers with ordered actuals.",
		"Capture environments and lifetime, generic/variadic and foreign ABI callbacks; checked-Go frontend connection.", syntaxPartial,
		backendEvidence{"integration/kinmokusei/function_value_test.go", "TestSourceBridgeFunctionValueDifferential"},
		backendEvidence{"integration/kinmokusei/function_value_test.go", "TestSourceBridgeFunctionValueFailures"},
		backendEvidence{"integration/kinmokusei/function_value_test.go", "TestBridgeFunctionValueBoundaries"},
		backendEvidence{"integration/kinmokusei/function_value_test.go", "TestBridgeFunctionValueRelocation"},
		backendEvidence{"integration/kinmokusei/cmd/bridge/main_test.go", "TestFunctionValueExecutableCLI"},
		backendEvidence{"kir/function_value_test.go", "TestFunctionValueTypesAndValidation"},
		backendEvidence{"kir/function_value_test.go", "TestFunctionValueExecutionAndIdentity"},
		backendEvidence{"kir/function_value_test.go", "TestFunctionValueEffectAndTypeTraversal"},
		backendEvidence{"kir/function_value_test.go", "TestFunctionValueOwnedBodyNativeSafety"},
		backendEvidence{"kir/function_value_foreign_test.go", "TestFunctionValueForeignDifferential"})
	functionValues.Implementation = append(functionValues.Implementation, "kir/function_value.go", "kir/function_value_emit.go", "integration/kinmokusei/function_value.go", "integration/kinmokusei/arrow.go")
	storageEvidence := []backendEvidence{
		{"integration/kinmokusei/callback_storage_test.go", "TestSourceBridgeCallbackStorageDifferential"},
		{"integration/kinmokusei/callback_storage_test.go", "TestSourceBridgeCallbackStorageFailures"},
		{"integration/kinmokusei/callback_storage_test.go", "TestBridgeCallbackStorageBoundaries"},
		{"integration/kinmokusei/callback_storage_test.go", "TestBridgeCallbackStorageRelocation"},
		{"integration/kinmokusei/cmd/bridge/main_test.go", "TestCallbackStorageExecutableCLI"},
		{"kir/callback_storage_test.go", "TestCallbackStorageExecutionAndIdentity"},
		{"kir/callback_storage_test.go", "TestCallbackStorageValidation"},
		{"kir/callback_storage_test.go", "TestCallbackStorageOwnedBodyNativeSafety"},
		{"kir/callback_storage_foreign_test.go", "TestCallbackStorageForeignDifferential"},
		{"kir/callback_storage_failure_test.go", "TestCallbackStorageFailureOrder"},
	}
	for _, capability := range []*backendCapability{&arrays, &aggregates, &functionValues} {
		capability.Scope += " Capture-free callbacks can be stored in nested record fields and fixed arrays, copied, replaced, ranged and invoked through checked value paths; callable-bearing values reject equality. Typed nil callbacks and recursive KIR zero initialization are supported; checked source permits nullable callbacks with null guards."
		capability.Evidence = append(capability.Evidence, storageEvidence...)
		capability.Evidence = append(capability.Evidence,
			backendEvidence{"integration/kinmokusei/function_nil_test.go", "TestSourceBridgeFunctionNilDifferential"},
			backendEvidence{"integration/kinmokusei/function_nil_test.go", "TestSourceBridgeFunctionNilFailures"},
			backendEvidence{"integration/kinmokusei/function_nil_test.go", "TestBridgeFunctionNilBoundaries"},
			backendEvidence{"integration/kinmokusei/function_nil_test.go", "TestBridgeFunctionNilRelocation"},
			backendEvidence{"integration/kinmokusei/cmd/bridge/main_test.go", "TestFunctionNilExecutableCLI"},
			backendEvidence{"kir/function_nil_test.go", "TestFunctionNilValidation"},
			backendEvidence{"kir/function_nil_test.go", "TestFunctionNilExecutionAndIdentity"},
			backendEvidence{"kir/function_nil_test.go", "TestFunctionNilOwnedGuardNativeSafety"},
			backendEvidence{"kir/function_nil_foreign_test.go", "TestFunctionNilForeignDifferential"},
			backendEvidence{"kir/function_nil_failure_test.go", "TestFunctionNilFailureOrder"})
		capability.Implementation = append(capability.Implementation, "kir/value_storage.go", "kir/record_emit.go", "kir/array.go", "kir/function_nil.go", "kir/call_arguments_cpp.go", "integration/kinmokusei/function_nil.go")
	}
	generics := implementedBackend("portable-generics", "Portable type parameters, constraints, instantiation and generic operations.", syntaxPartial,
		"Constructed-KIR any-constrained identity emits native Go generics/C++ templates. Checked source generic functions instead specialize to shared concrete KIR functions: explicit/partial/inferred arguments, scalar/record/fixed-array/callback values, comparable and source type-set constraints, fixed-width numeric operations, same-type recursion and isolated capture-free local helpers.",
		"Nominal generic types/methods, external generic library APIs, owners/captures, unsupported value families, constraint-dependent inference and polymorphic recursion; source does not emit an open generic API.", syntaxPartial,
		kirEvidence("TestPortableTemplateUsesGoGenericAndCPPTemplate"),
		backendEvidence{"integration/kinmokusei/generic_test.go", "TestSourceBridgeGenericDifferential"},
		backendEvidence{"integration/kinmokusei/generic_test.go", "TestSourceBridgeGenericFailures"},
		backendEvidence{"integration/kinmokusei/generic_test.go", "TestBridgeGenericRelocation"},
		backendEvidence{"integration/kinmokusei/generic_validation_test.go", "TestBridgeGenericBoundaries"},
		backendEvidence{"integration/kinmokusei/generic_validation_test.go", "TestBridgeGenericIdentityAndReuse"},
		backendEvidence{"integration/kinmokusei/generic_validation_test.go", "TestBridgeGenericExpansionLimit"},
		backendEvidence{"integration/kinmokusei/cmd/bridge/main_test.go", "TestGenericExecutableCLI"})
	generics.Implementation = append(generics.Implementation, "integration/kinmokusei/generic.go", "integration/kinmokusei/generic_inference.go", "integration/kinmokusei/function_work.go", "integration/kinmokusei/types.go")
	generics.Scope += " Checked generic transparent aliases compose value signatures and structural inference."
	generics.Evidence = append(generics.Evidence, backendEvidence{"integration/kinmokusei/generic_alias_test.go", "TestSourceBridgeGenericAliasDifferential"})
	generics.Scope += " Relative source modules share checked concrete specializations, including diamond dependencies."
	generics.Evidence = append(generics.Evidence, backendEvidence{"integration/kinmokusei/modules_test.go", "TestSourceBridgeModuleDifferential"}, backendEvidence{"integration/kinmokusei/modules_validation_test.go", "TestBridgeModuleRelocationAndReuse"})
	modules := implementedBackend("source-module-imports", "Checked source module imports, symbol linkage and initialization dependencies.", syntaxPartial,
		"Checked relative named Kinmokusei imports link functions, capture-free arrows, value aliases, scalar compile-time constants, constraints and shared generic specializations into one Go/C++ program; dependency helper name collisions, scope diagnostics, root entry identity and relocation are tested.",
		"Package/foreign imports, mutable/runtime-initialized globals and initialization dependencies, re-exports and public non-scalar library contracts; checked-Go source adapter linkage.", syntaxPartial,
		backendEvidence{"integration/kinmokusei/modules_test.go", "TestSourceBridgeModuleDifferential"}, backendEvidence{"integration/kinmokusei/modules_test.go", "TestSourceBridgeModuleFailures"}, backendEvidence{"integration/kinmokusei/modules_validation_test.go", "TestBridgeModuleBoundaries"}, backendEvidence{"integration/kinmokusei/modules_validation_test.go", "TestBridgeModuleRelocationAndReuse"}, backendEvidence{"integration/kinmokusei/cmd/bridge/modules_test.go", "TestModuleExecutableCLI"})
	modules.Implementation = []string{"integration/kinmokusei/modules.go", "integration/kinmokusei/bridge.go", "integration/kinmokusei/function_work.go"}
	modules.Implementation = append(modules.Implementation, "integration/kinmokusei/global_constants.go")
	modules.Evidence = append(modules.Evidence, backendEvidence{"integration/kinmokusei/global_constants_test.go", "TestSourceBridgeGlobalConstantDifferential"})
	modules.Scope += " Explicit declaration exports, named/empty export lists and legacy per-file visibility compose across supported value/type/constraint declarations. Checked public-name-to-local-identity mappings are validated. Scalar function exports additionally lower to separate Go/C++ library artifacts; source export never implies a C ABI export."
	modules.Implementation = append(modules.Implementation, "integration/kinmokusei/exports.go", "integration/kinmokusei/library.go", "kir/library.go")
	modules.Evidence = append(modules.Evidence, backendEvidence{"integration/kinmokusei/exports_test.go", "TestSourceBridgeExportDifferential"}, backendEvidence{"integration/kinmokusei/exports_test.go", "TestSourceBridgeExportFailures"}, backendEvidence{"integration/kinmokusei/exports_validation_test.go", "TestBridgeExportBoundaries"}, backendEvidence{"integration/kinmokusei/exports_validation_test.go", "TestBridgeExportIdentity"}, backendEvidence{"integration/kinmokusei/exports_validation_test.go", "TestBridgeExportPerFileAndRoots"}, backendEvidence{"integration/kinmokusei/exports_validation_test.go", "TestBridgeExportMetadata"}, backendEvidence{"integration/kinmokusei/cmd/bridge/exports_test.go", "TestExportExecutableCLI"}, backendEvidence{"integration/kinmokusei/library_native_test.go", "TestSourceLibraryDifferential"}, backendEvidence{"integration/kinmokusei/library_validation_test.go", "TestBridgeLibraryBoundaries"})
	return []backendCapability{
		implementedBackend("boolean-values", "Boolean value representation and literals.", syntaxSupported, "bool values and true/false through both emitters and checked source.", "", syntaxSupported, native),
		implementedBackend("fixed-width-integers", "Signed and unsigned 8/16/32/64-bit value representation.", syntaxSupported, "All eight fixed-width integer types through both emitters and checked source.", "", syntaxSupported, updates),
		pendingBackend("machine-width-integers", "Target-defined int, uint and uintptr with checked width rules."),
		pendingBackend("floating-point", "float32/float64 values, literals and specified arithmetic behavior."),
		pendingBackend("complex-values", "Complex values, literals and arithmetic."),
		pendingBackend("strings", "String values, literals, byte/Unicode operations and conversions."),
		arrays,
		pendingBackend("slices", "Slices, views, construction, indexing, append/copy and alias semantics."),
		pendingBackend("maps", "Maps with supported key/value types, lookup, update, deletion and iteration."),
		aggregates,
		namedTypes,
		pendingBackend("pointers-nullability", "Safe pointer/reference and nullable values, dereference and identity."),
		implementedBackend("constants", "Constant expressions and local/package constant declarations across value types.", syntaxPartial, "Checked frontend local and top-level fixed-width integer/bool compile-time constants, checked imported dependencies, preserved type widths and exact folding; local runtime read-only snapshots remain supported.", "Non-scalar and machine-width constant families, runtime global initialization, and public constant library APIs.", syntaxPartial, constants, bridgeEvidence("TestBridgeRejectsConstantOverflowLikeGo"), backendEvidence{"integration/kinmokusei/global_constants_test.go", "TestSourceBridgeGlobalConstantDifferential"}, backendEvidence{"integration/kinmokusei/global_constants_validation_test.go", "TestBridgeGlobalConstantBoundaries"}, backendEvidence{"integration/kinmokusei/global_constants_validation_test.go", "TestBridgeGlobalConstantResolutionGuards"}, backendEvidence{"integration/kinmokusei/global_constants_validation_test.go", "TestBridgeGlobalConstantIdentity"}, backendEvidence{"integration/kinmokusei/cmd/bridge/global_constants_test.go", "TestGlobalConstantExecutableCLI"}),
		implementedBackend("local-bindings", "Local declarations and assignments, including simultaneous writes and addressable targets.", syntaxPartial, "Scalar/array/record bindings; checked-Go scalar simultaneous/grouped declarations; direct frontend identifier, array-element and identifier-rooted record-field writes.", "Dereference/general addressable targets and source multi-value bindings.", syntaxPartial, updates, backendEvidence{"internal/compiler/kir_assignment_test.go", "TestKIRScalarAssignmentSourceDifferential"}, backendEvidence{"internal/compiler/kir_declaration_test.go", "TestKIRScalarDeclarationSourceDifferential"}),
		pendingBackend("global-initialization", "Package/global variables, dependency-ordered initialization and init functions."),
		implementedBackend("numeric-operations", "Operators, conversions and evaluation order across numeric types.", syntaxPartial, "Fixed-width scalar arithmetic, comparisons, updates, wrapping, contextual shifts and integer min/max with exact constant folding and ordered eager operands.", "Machine-width, floating/complex operations and general effect-bearing values.", syntaxPartial, updates, bridgeEvidence("TestSourceBridgeContextDifferential"), backendEvidence{"integration/kinmokusei/minmax_test.go", "TestSourceBridgeMinMaxDifferential"}, backendEvidence{"kir/minmax_failure_test.go", "TestMinMaxFailureOrder"}, backendEvidence{"kir/minmax_foreign_test.go", "TestMinMaxForeignDifferential"}),
		implementedBackend("direct-functions", "Direct functions, recursive calls and ordinary result/void signatures across value types.", syntaxPartial, "Checked direct functions and capture-free const arrows at top/local scope with scalar/array/record or void results; arrow composition and hosted executable entry generation for both targets.", "Owned/nominal aggregate signatures, separate public library linkage, captures and void program entry.", syntaxPartial, native, bridgeEvidence("TestSourceBridgeCallDifferential"), backendEvidence{"integration/kinmokusei/calls_test.go", "TestSourceBridgeCallFailures"}, backendEvidence{"kir/void_test.go", "TestVoidRejectsValueContexts"}, backendEvidence{"integration/kinmokusei/arrow_test.go", "TestSourceBridgeArrowDifferential"}, backendEvidence{"integration/kinmokusei/arrow_test.go", "TestBridgeArrowBoundaries"}, backendEvidence{"integration/kinmokusei/cmd/bridge/main_test.go", "TestExecutableCLI"}, backendEvidence{"kir/executable_test.go", "TestExecutableEntryTypesAndIdentity"}),
		pendingBackend("multiple-results", "Multiple/named results and destructuring with correct evaluation order."),
		pendingBackend("variadics", "Variadic parameters, calls and spread arguments."),
		generics,
		functionValues,
		methods,
		pendingBackend("interfaces", "Interfaces, dynamic dispatch, assertions and type-set behavior."),
		implementedBackend("blocks-conditionals", "Lexical blocks, if/else chains and scoped initializers across value types.", syntaxPartial, "Scalar checked source, nested conditionals and checked-Go if initializers; constructed-KIR owner blocks.", "General source-owned values and non-scalar initializers.", syntaxPartial, native, backendEvidence{"internal/compiler/kir_return_test.go", "TestKIRIfInitializerSourceDifferential"}, backendEvidence{"kir/scope_test.go", "TestOwnedScopeDifferentialAndNativeSafety"}),
		implementedBackend("returns", "Early/all-path returns with value transfer and cleanup.", syntaxPartial, "Scalar and bare void source returns; constructed-KIR scalar-owner early-return and void-fallthrough cleanup.", "General source ownership, aggregate and multiple-result returns.", syntaxPartial, backendEvidence{"internal/compiler/kir_return_test.go", "TestKIRBranchReturnSourceDifferential"}, backendEvidence{"kir/return_test.go", "TestOwnedBranchReturnDifferentialAndNativeSafety"}, backendEvidence{"kir/void_test.go", "TestVoidOwnedDifferentialAndNativeSafety"}, bridgeEvidence("TestSourceBridgeJumpDifferential")),
		implementedBackend("while-loops", "Condition-controlled loops, nested scopes and loop-carried values.", syntaxPartial, "Direct frontend scalar while, nesting and early returns.", "Owned/aggregate backedges; checked-Go loop connection; guaranteed-return analysis.", syntaxPartial, bridgeEvidence("TestSourceBridgeWhileDifferential")),
		forLoops,
		implementedBackend("range-loops", "Range/iterator loops over collections and supported iterator forms.", syntaxPartial, "Direct frontend fixed-width integer (including scalar aliases/enums/defined types) and scalar-array value ranges; bound/array snapshots, fresh mutable/const/blank bindings and nested switch/loop jumps.", "Other collection/channel/iterator ranges, named array index bindings, captures, general generic bounds, machine-width types and checked-Go connection.", syntaxPartial, backendEvidence{"integration/kinmokusei/range_test.go", "TestSourceBridgeRangeDifferential"}, backendEvidence{"integration/kinmokusei/range_test.go", "TestBridgeRangeBoundaries"}, backendEvidence{"integration/kinmokusei/enum_test.go", "TestSourceBridgeEnumDifferential"}, backendEvidence{"integration/kinmokusei/method_test.go", "TestSourceBridgeMethodDifferential"}),
		implementedBackend("loop-jumps", "Break/continue and goto with nearest-loop/labeled targets and scope/lifetime safety.", syntaxPartial, "Unlabeled scalar while/for jumps, including nested branches and for-post execution on continue.", "Labeled/goto targets and ownership backedges; checked-Go loop connection.", syntaxPartial, bridgeEvidence("TestSourceBridgeJumpDifferential"), bridgeEvidence("TestSourceBridgeForDifferential"), backendEvidence{"kir/loop_jump_test.go", "TestLoopJumpValidationBoundaries"}),
		implementedBackend("switches", "Value/type switches, case scopes and fallthrough semantics.", syntaxPartial, "Scalar value switches on both backends and direct frontend; ordered runtime cases, default, fallthrough, lexical scopes and nearest break/continue targets.", "Type/non-scalar switches, ownership joins, labeled jumps and checked-Go connection.", syntaxPartial, backendEvidence{"kir/switch_test.go", "TestSwitchValidationBoundaries"}, backendEvidence{"kir/switch_foreign_test.go", "TestSwitchForeignDifferential"}, backendEvidence{"integration/kinmokusei/switch_test.go", "TestSourceBridgeSwitchDifferential"}),
		pendingBackend("deferred-cleanup", "Deferred calls with argument capture, ordering and unwind cleanup."),
		pendingBackend("exceptions-panic", "Source errors/exceptions, panic/recover and safe boundary unwinding."),
		pendingBackend("tasks-concurrency", "Tasks/goroutines, synchronization and specified scheduling observations."),
		pendingBackend("channels-select", "Channels, send/receive/close and select behavior."),
		modules,
		pendingBackend("standard-library", "An explicit mapped standard-library surface with independent behavior tests."),
		implementedBackend("automatic-ownership", "Automatic resource ownership, transfer and release across value/aggregate graphs.", syntaxPartial, "Constructed-KIR hosted scalar owners; C++ move-only RAII, Go managed representation.", "Source-owned values, aggregate/nested resources and general escape analysis; Go GC timing is not C++ RAII timing.", syntaxUnsupported, backendEvidence{"kir/owned_test.go", "TestOwnedScalarDifferentialAndNativeSafety"}, backendEvidence{"kir/owned_validation_test.go", "TestOwnedScalarRejectsUnsafePrograms"}),
		implementedBackend("borrowing-aliases", "Automatic read/mutable borrow contracts, alias checks and safe call lifetimes.", syntaxPartial, "KIR parameter inference, concrete scalar-owner reads and generic borrow/move probes.", "Source alias/capture/escape analysis and general mutable aggregate borrows.", syntaxUnsupported, kirEvidence("TestOwnershipInferenceMatchesHandwrittenGoAndEmitsAutomaticCPPBorrows"), kirEvidence("TestCPPInternalMutableBorrowRequiresExclusiveVariable")),
		pendingBackend("shared-weak-references", "Safe shared/weak graph edges, stale-reference detection and cycle policy."),
		pendingBackend("c-abi-exports", "C ABI exports for ABI-safe values with checked layout and lifetime boundaries."),
	}
}

func backendCatalog(target string) []backendCapability {
	rows := commonBackendCatalog()
	if target == "cpp" {
		for i := range rows {
			if rows[i].ID == "pointers-nullability" {
				rows[i].Status = syntaxPartial
				rows[i].Scope = "Optional read-only scalar Ref descriptors borrow existing Box storage, preserve identity and return checked {ok,value} reads. Lexical origin tracking prevents invalidation; reference results/storage and native/public transport are rejected. Connected by the independent C++ source frontend, not the retained Kinmokusei bridge."
				rows[i].Remaining = "Mutable/aggregate references, escaping lifetime contracts, raw pointers, rebind/conditional/backedge joins and native/public reference ABI."
				rows[i].Implementation = []string{"kir/scalar_reference.go", "kir/reference_flow.go", "kir/reference_cpp.go", "kir/ownership_validate.go", "kir/ownership_effects.go"}
				rows[i].Evidence = []backendEvidence{{"kir/scalar_reference_test.go", "TestScalarReferenceValidation"}, {"kir/scalar_reference_test.go", "TestScalarReferenceRejectsLifetimeViolations"}, {"internal/cppfrontendtest/scalar_references_test.go", "TestCPPFrontendScalarReferencesDifferential"}}
			}
			if rows[i].ID == "automatic-ownership" {
				rows[i].Scope = "Hosted scalar Box owners and flat records containing direct scalar-owner fields; C++ move-only RAII, automatic parameter borrow/consume inference and whole-record transfer. The independent C++ frontend connects construction, field reads, calls, returns, imports and private library use."
				rows[i].Remaining = "Nested owning resources, owner containers, partial moves/writes, general native payloads, mutable aggregate/escaping borrows and bounded allocators; the retained Kinmokusei bridge does not expose these source owners."
				rows[i].Implementation = append(rows[i].Implementation, "kir/owned_records.go", "kir/owned_record_emit.go")
				rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/owned_records_test.go", "TestOwnedRecordValidation"}, backendEvidence{"kir/owned_records_test.go", "TestOwnedRecordConstructionTransfersFields"}, backendEvidence{"kir/owned_record_native_test.go", "TestOwnedRecordFreshDiscardNativeSafety"}, backendEvidence{"internal/cppfrontendtest/owned_records_test.go", "TestCPPFrontendOwnedRecordsDifferential"})
			}
			if rows[i].ID == "borrowing-aliases" {
				rows[i].Scope = "Read/mutable scalar-owner borrows, automatic mutation/consumption inference through recursive call graphs, read-only local KIR metadata, alias checks and nonescaping value results. Hosted source Box updates use native C++ references and preserve the existing allocation."
				rows[i].Remaining = "General mutable aggregate/field borrows, escaping reference/lifetime inference, native-resource contracts, mutable callbacks and ownership backedges; the retained Kinmokusei bridge does not expose source Box values."
				rows[i].Implementation = append(rows[i].Implementation, "kir/owned_mutation.go", "kir/ownership_effects.go", "kir/ownership_validate.go")
				rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/owned_borrows_test.go", "TestOwnedBorrowInferenceAndValidation"}, backendEvidence{"kir/owned_borrows_test.go", "TestOwnedBorrowRejections"}, backendEvidence{"kir/owned_borrows_test.go", "TestOwnedBorrowReadOnlyRoundTripAndTransfer"}, backendEvidence{"internal/cppfrontendtest/owned_borrows_test.go", "TestCPPFrontendOwnedBorrowsDifferential"})
			}
		}
	}
	if target == "go" {
		return append(rows,
			pendingBackend("go-foreign-c-abi", "Import external C/C++ only through an available C ABI surface; no automatic arbitrary C++ wrapping."),
			implementedBackend("go-intrinsic-fallbacks", "Portable fallbacks for source/KIR C++-specific operations with preserved results.", syntaxPartial, "Registered cpp.move has a Go identity fallback; portable generic identity executes.", "A broader intrinsic set and source-level fallback selection.", syntaxUnsupported, kirEvidence("TestEncodeAndDualBackendIntrinsicFallback"), kirEvidence("TestPortableTemplateUsesGoGenericAndCPPTemplate")),
			implementedBackend("go-module-integration", "Generated Go package/module integration usable by ordinary Go consumers.", syntaxPartial, "Checked scalar Kinmokusei library exports emit a separate Go package consumed by an independent Go module; the CLI artifact path is exercised as well. Public type contracts and arbitrary Go package imports remain pending.", "Records, callbacks, generic public APIs and arbitrary Go package imports.", syntaxPartial, backendEvidence{"integration/kinmokusei/library_native_test.go", "TestSourceLibraryDifferential"}, backendEvidence{"integration/kinmokusei/cmd/bridge/library_test.go", "TestLibraryCLIArtifacts"}),
			pendingBackend("go-nim-c-pipeline", "Integrated and tested KIR -> Go -> retained Go-to-Nim -> Nim -> C output."),
		)
	}
	if target != "cpp" {
		return nil
	}
	connectCPPBackendFloatingPoint(rows)
	connectCPPBackendComplexValues(rows)
	connectCPPBackendSharedBoxes(rows)
	connectCPPBackendInterfaces(rows)
	connectCPPBackendTasks(rows)
	connectCPPBackendChannels(rows)
	connectCPPBackendSourceErrors(rows)
	connectCPPBackendDeferredCalls(rows)
	connectCPPBackendDynamicArrays(rows)
	connectCPPBackendGenericLoops(rows)
	connectCPPBackendDynamicAlgorithms(rows)
	connectCPPBackendDynamicSelection(rows)
	connectCPPBackendDynamicSort(rows)
	connectCPPBackendDynamicFlatMap(rows)
	connectCPPBackendDynamicValues(rows)
	connectCPPBackendDynamicExtract(rows)
	connectCPPDynamicSplice(rows, false)
	connectCPPGuardedCalls(rows, false)
	connectCPPBackendMaps(rows)
	connectCPPMapSnapshots(rows, false)
	connectCPPMapBulk(rows, false)
	connectCPPValueCollections(rows, false)
	connectCPPMapRanges(rows, false)
	connectCPPMapPairs(rows, false)
	connectCPPTupleSpread(rows, false)
	connectCPPTupleSequences(rows, false)
	connectCPPTupleTransforms(rows, false)
	connectCPPGenericRest(rows, false)
	connectCPPRestDefaults(rows, false)
	connectCPPGenericDefaults(rows, false)
	connectCPPGenericFunctionValues(rows, false)
	connectCPPGenericDefer(rows, false)
	connectCPPOrderedNumeric(rows, false)
	connectCPPNumericConstraints(rows, false)
	connectCPPGenericUpdates(rows, false)
	connectCPPGenericBuiltins(rows, false)
	connectCPPGenericConversions(rows, false)
	connectCPPNumericTargets(rows, false)
	connectCPPGenericSteps(rows, false)
	connectCPPGenericLayout(rows, false)
	connectCPPGenericRecords(rows, false)
	connectCPPCopyRecords(rows, false)
	connectCPPNestedStorage(rows, false)
	connectCPPDynamicFlat(rows, false)
	connectCPPArrayReads(rows, false)
	connectCPPFixedFilter(rows, false)
	connectCPPMixedConcat(rows, false)
	connectCPPCheckedFixedAccess(rows, false)
	connectCPPMapValues(rows, false)
	connectCPPNestedMaps(rows, false)
	connectCPPAutomaticValueFlow(rows, false)
	connectCPPMapReadKeys(rows, false)
	connectCPPAggregateGenerics(rows, false)
	connectCPPGenericCallbacks(rows, false)
	connectCPPSymbolicReferences(rows, false)
	connectCPPGenericCollections(rows, false)
	connectCPPGenericIntegerText(rows, false)
	connectCPPStringAppend(rows, false)
	connectCPPAlgorithmRanges(rows, false)
	connectCPPHexRanges(rows, false)
	connectCPPDynamicBytes(rows, false)
	rows[len(rows)-1] = implementedBackend("c-abi-exports", rows[len(rows)-1].Goal, syntaxPartial,
		"C++ extern C scalar entry export and linked native execution; checked Kinmokusei export c symbols are preserved by the frontend bridge.", "General ABI-safe layouts/resources and Go C-wrapper generation.", syntaxPartial,
		backendEvidence{"internal/compiler/kir_test.go", "TestDirectCPPBuildConsumesKIR"}, backendEvidence{"integration/kinmokusei/modules_validation_test.go", "TestBridgeModuleBoundaries"})
	rows = append(rows,
		implementedBackend("cpp-foreign-functions", "Native C++ free functions, overload/template instantiation and observable call ordering.", syntaxPartial, "Explicitly trusted nonthrowing scalar/fixed-array value parameters and results (or void), pure/stateful effects, exact native overload selection and nested std::array value-copy checks. Call-scoped const-ref, const-span and const-span-fixed native arguments borrow wrapper value snapshots under an explicit trusted noEscape contract. Explicit string-view mode passes owning source strings as call-scoped native byte views; string-value results require exact owning std::string returns. Explicit string-value arguments move wrapper snapshots and string-const-ref arguments borrow those snapshots. Dynamic/fixed read-only span results copy into fixed arrays under explicit lifetime contracts, checking dynamic lengths before access. Explicit const-ref-copy results materialize independent scalar/string/fixed-array values under an until-copy contract. Explicit string-view-copy results materialize owning strings under a trusted until-copy lifetime contract. Length-delimited string-buffer arguments preserve embedded NUL with automatic byte counts. Read-only scalar const-buffer parameters expand to pointer/count pairs. Checked c-string arguments reject embedded NUL before lending const char pointers. Explicit array-value/array-const-ref modes support owning string-array parameters and results; array-const-span/array-const-span-fixed lend string-bearing snapshots. Structured scalar/string/fixed-array type and integer/boolean constant arguments select concrete free-function specializations.", "Retained-bridge import cpp, mutable/reference-result/general-owner signatures, general template discovery and arbitrary native type/template-template arguments, exception contracts and automatic C ABI conversion.", syntaxUnsupported, backendEvidence{"kir/foreign_span_result_test.go", "TestForeignSpanResultContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_span_result_test.go", "TestCPPFrontendCPPImportSpanResultSignature"}, backendEvidence{"internal/cppfrontendtest/cpp_import_span_result_trap_test.go", "TestCPPFrontendCPPImportSpanResultTrap"}, backendEvidence{"kir/foreign_reference_result_test.go", "TestForeignReferenceResultContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_reference_result_test.go", "TestCPPFrontendCPPImportReferenceResultSignature"}, backendEvidence{"kir/foreign_view_result_test.go", "TestForeignViewResultContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_view_result_test.go", "TestCPPFrontendCPPImportViewResultSignature"}, backendEvidence{"kir/foreign_string_buffer_test.go", "TestForeignStringBufferContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_string_buffer_test.go", "TestCPPFrontendCPPImportStringBufferSignature"}, backendEvidence{"kir/foreign_const_buffer_test.go", "TestForeignConstBufferContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_buffer_test.go", "TestCPPFrontendCPPImportBufferSignature"}, backendEvidence{"kir/foreign_cpp_test.go", "TestForeignCPPDifferential"}, backendEvidence{"kir/foreign_array_span_test.go", "TestForeignArraySpanContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_array_span_test.go", "TestCPPFrontendCPPImportArraySpanSignature"}, backendEvidence{"kir/foreign_string_template_test.go", "TestForeignStringTemplateContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_string_template_test.go", "TestCPPFrontendCPPImportStringTemplateSignature"}, backendEvidence{"kir/foreign_array_value_test.go", "TestForeignArrayValueContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_array_value_test.go", "TestCPPFrontendCPPImportArrayValueSignature"}, backendEvidence{"kir/foreign_c_string_test.go", "TestForeignCStringContract"}, backendEvidence{"kir/foreign_c_string_test.go", "TestForeignCStringTrapEffects"}, backendEvidence{"internal/cppfrontendtest/cpp_import_c_string_test.go", "TestCPPFrontendCPPImportCStringNULTrap"}, backendEvidence{"kir/foreign_template_test.go", "TestForeignTemplateContract"}, backendEvidence{"kir/foreign_array_template_test.go", "TestForeignArrayTemplateContract"}, backendEvidence{"kir/foreign_array_template_test.go", "TestForeignFixedSpanContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_fixed_span_test.go", "TestCPPFrontendCPPImportFixedSpanSignature"}, backendEvidence{"kir/foreign_template_specialization_test.go", "TestForeignTemplateSpecialization"}, backendEvidence{"internal/cppfrontendtest/cpp_import_template_test.go", "TestCPPFrontendCPPImportTemplateConstantSignature"}, backendEvidence{"internal/cppfrontendtest/cpp_import_template_test.go", "TestCPPFrontendCPPImportTemplateSignature"}, backendEvidence{"kir/foreign_cpp_test.go", "TestForeignCPPHeaderContract"}, backendEvidence{"kir/foreign_effects_test.go", "TestForeignEffectsDifferential"}, backendEvidence{"kir/void_foreign_test.go", "TestVoidForeignDifferential"}, backendEvidence{"kir/nested_array_foreign_test.go", "TestNestedArrayForeignDifferential"}, backendEvidence{"kir/nested_array_contract_test.go", "TestNestedArrayForeignHeaderContract"}, backendEvidence{"kir/foreign_parameter_passing_test.go", "TestForeignParameterPassingDifferential"}, backendEvidence{"kir/foreign_parameter_passing_test.go", "TestForeignParameterPassingValidation"}, backendEvidence{"kir/foreign_parameter_passing_test.go", "TestForeignParameterPassingRoundtrip"}, backendEvidence{"kir/foreign_span_test.go", "TestForeignSpanContract"}, backendEvidence{"kir/foreign_string_view_test.go", "TestForeignStringViewContract"}, backendEvidence{"kir/foreign_result_passing_test.go", "TestForeignStringResultContract"}, backendEvidence{"kir/foreign_string_parameter_test.go", "TestForeignStringParameterContract"}, backendEvidence{"internal/cppfrontendtest/cpp_import_string_result_test.go", "TestCPPFrontendCPPImportStringParameterSignature"}, backendEvidence{"internal/cppfrontendtest/cpp_import_string_result_test.go", "TestCPPFrontendCPPImportStringResultSignature"}, backendEvidence{"internal/cppfrontendtest/cpp_import_test.go", "TestCPPFrontendCPPImportDifferential"}),
		cppNativeObjectsCapability(),
		cppVerifiedContractsCapability(),
		implementedBackend("cpp-native-intrinsics", "Backend-specific builtin operations with checked contracts and explicit portability rules.", syntaxPartial, "Registered cpp.move emits std::move with KIR ownership validation.", "A broader builtin set and source access; arbitrary C++ injection is not certified.", syntaxUnsupported, kirEvidence("TestEncodeAndDualBackendIntrinsicFallback"), kirEvidence("TestOwnershipInferenceRejectsBorrowConsumeAndUseAfterConsume")),
		implementedBackend("cpp-freestanding", "Runtime-free kernel/driver/firmware output with audited target dependencies.", syntaxPartial, "Checked-Go scalar freestanding C++ object with symbol/static-data gates.", "Direct frontend target selection, non-scalar freestanding storage and target matrix.", syntaxUnsupported, backendEvidence{"internal/compiler/kir_test.go", "TestDirectCPPBuildConsumesKIR"}),
		cppBoundedBoxesCapability(),
		pendingBackend("cpp-bounded-work", "Target stack, call/loop/destruction work bounds and separately validated WCET assumptions."),
		pendingBackend("cpp-low-level-memory", "Checked low-level layout, MMIO/volatile, atomics and target intrinsic boundaries."),
	)
	connectCPPGenericBits(rows, false)
	return rows
}

func summarizeBackend(target string, rows []backendCapability) backendTargetProgress {
	r := backendTargetProgress{Target: target, CommonTotal: 40, Total: len(rows), Capabilities: rows}
	for _, row := range rows {
		switch row.Status {
		case syntaxSupported:
			r.Supported++
		case syntaxPartial:
			r.Partial++
		case syntaxUnsupported:
			r.Unsupported++
		}
	}
	r.SupportedPercent = percent(r.Supported, r.Total)
	r.ReachPercent = percent(r.Supported+r.Partial, r.Total)
	return r
}

func collectBackendProgress(root string) (backendProgress, error) {
	r := backendProgress{CatalogVersion: backendCatalogVersion,
		Metric:         "Versioned planned KIR capability families, not whole Go/C++ syntax coverage or remaining effort",
		EvidencePolicy: "Reviewed implementation scope and named test references; collection checks references, does not execute or certify those tests. See docs/verification-results.md for actual runs."}
	for _, target := range []string{"go", "cpp"} {
		rows := backendCatalog(target)
		if err := validateBackendCatalog(root, rows); err != nil {
			return backendProgress{}, fmt.Errorf("%s backend catalog: %w", target, err)
		}
		r.Targets = append(r.Targets, summarizeBackend(target, rows))
	}
	return r, nil
}

func validBackendStatus(s syntaxStatus) bool {
	return s == syntaxSupported || s == syntaxPartial || s == syntaxUnsupported
}

func validateBackendCatalog(root string, rows []backendCapability) error {
	seen := map[string]bool{}
	parsed := map[string]*ast.File{}
	for _, row := range rows {
		if row.ID == "" || seen[row.ID] || strings.TrimSpace(row.Goal) == "" || strings.TrimSpace(row.Scope) == "" || !validBackendStatus(row.Status) || !validBackendStatus(row.SourceStatus) {
			return fmt.Errorf("invalid or duplicate capability %q", row.ID)
		}
		seen[row.ID] = true
		if (row.Status == syntaxSupported) != (strings.TrimSpace(row.Remaining) == "") {
			return fmt.Errorf("%s: only completed goals may have no remaining work", row.ID)
		}
		if row.Status == syntaxUnsupported && row.SourceStatus != syntaxUnsupported || row.Status == syntaxPartial && row.SourceStatus == syntaxSupported {
			return fmt.Errorf("%s: frontend connection exceeds backend support", row.ID)
		}
		if row.Status != syntaxUnsupported && (len(row.Evidence) == 0 || len(row.Implementation) == 0) {
			return fmt.Errorf("%s: implementation and test evidence required", row.ID)
		}
		for _, path := range row.Implementation {
			if err := checkBackendPath(root, path); err != nil {
				return fmt.Errorf("%s: %w", row.ID, err)
			}
		}
		sourceEvidence := false
		for _, evidence := range row.Evidence {
			if err := checkBackendPath(root, evidence.Path); err != nil {
				return fmt.Errorf("%s: %w", row.ID, err)
			}
			if !strings.HasSuffix(evidence.Path, "_test.go") || !strings.HasPrefix(evidence.Test, "Test") {
				return fmt.Errorf("%s: evidence must name a Go test", row.ID)
			}
			file := parsed[evidence.Path]
			if file == nil {
				var err error
				file, err = parser.ParseFile(token.NewFileSet(), filepath.Join(root, evidence.Path), nil, 0)
				if err != nil {
					return err
				}
				parsed[evidence.Path] = file
			}
			found := false
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && fn.Recv == nil && fn.Name.Name == evidence.Test && fn.Body != nil && fn.Type.Params.NumFields() == 1 && fn.Type.Results.NumFields() == 0 {
					param, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
					if ok {
						typ, ok := param.X.(*ast.SelectorExpr)
						if ok {
							pkg, ok := typ.X.(*ast.Ident)
							found = ok && pkg.Name == "testing" && typ.Sel.Name == "T"
						}
					}
				}
			}
			if !found {
				return fmt.Errorf("%s: missing test %s in %s", row.ID, evidence.Test, evidence.Path)
			}
			sourceEvidence = sourceEvidence || strings.HasPrefix(evidence.Path, "integration/kinmokusei/")
		}
		if row.SourceStatus != syntaxUnsupported && !sourceEvidence {
			return fmt.Errorf("%s: direct frontend connection requires integration evidence", row.ID)
		}
	}
	return nil
}

func checkBackendPath(root, path string) error {
	if !filepath.IsLocal(path) || strings.Contains(path, "\\") || filepath.ToSlash(filepath.Clean(path)) != path {
		return fmt.Errorf("non-portable evidence path %q", path)
	}
	info, err := os.Stat(filepath.Join(root, path))
	if err != nil {
		return fmt.Errorf("missing evidence path %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("evidence path is not a file: %q", path)
	}
	return nil
}

func backendSummaryMarkdown(progress backendProgress) string {
	var out strings.Builder
	out.WriteString("| KIR target | Complete | Partial | Pending | Planned total | Complete rate | Including partial |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, target := range progress.Targets {
		fmt.Fprintf(&out, "| %s | %d | %d | %d | %d | %.1f%% | %.1f%% |\n", target.Target, target.Supported, target.Partial, target.Unsupported, target.Total, target.SupportedPercent, target.ReachPercent)
	}
	return out.String()
}

func progressMarkdown(syntax syntaxProgress, progress backendProgress) string {
	var out strings.Builder
	out.WriteString("# Backend implementation progress\n\n")
	fmt.Fprintf(&out, "Catalog version: **%d**. Generated from `tools/coverage-report/backend_progress.go`.\n\n", progress.CatalogVersion)
	out.WriteString("This is a fixed planned-capability checklist, not a percentage of all Go or C++ syntax, arbitrary programs, test coverage, or remaining engineering effort. Common semantic goals have the same IDs on both targets. Go has 40 common + 4 target-specific goals; C++ has 40 common + 8 target-specific goals. The target totals therefore have different denominators. No overall average is reported.\n\n")
	out.WriteString("`supported` means the entire stated goal is implemented within its explicit scope; `partial` means useful but bounded implementation with outstanding work; `unsupported` means planned and not connected in this KIR path. Complete rate is supported/total. Reach is (supported+partial)/total, with no fractional credit for partial rows. Dependencies between goals and unequal implementation cost mean these are checklist rates, not time estimates.\n\n")
	out.WriteString("The source column separately records the direct checked Kinmokusei frontend connection. Backend-only ownership/generic/foreign functionality is not counted as source availability. Source status does not imply integration into the frontend's normal CLI. C++ native imports remain unconnected in this retained bridge; the independent C++ frontend tracks explicit-catalog imports in docs/cpp-source-progress.md. Go external C++ access requires an existing C ABI, not automatic arbitrary C++ wrapping. Native C++ syntax that Kinmokusei never needs to express is not a compatibility obligation.\n\n")
	out.WriteString(backendSummaryMarkdown(progress))
	fmt.Fprintf(&out, "\nSeparate retained Go -> Nim catalog: **%d/%d = %.1f%%** supported; **%d/%d = %.1f%%** including partial. These counts do not measure either KIR emitter. See [Go syntax progress](go-syntax-progress.md).\n\n", syntax.Supported, syntax.Total, syntax.SupportedPercent, syntax.Supported+syntax.Partial, syntax.Total, syntax.ReachPercent)
	out.WriteString("## Updating and verifying the checklist\n\nFrom the project root:\n\n```sh\ngo run -buildvcs=false ./tools/coverage-report -progress-only\ngo run -buildvcs=false ./tools/coverage-report -progress-only -format=json\ngo test ./tools/coverage-report -run 'TestBackend|TestProgress'\n```\n\n")
	out.WriteString("Progress-only collection performs no compiler workload execution and creates no report-owned temporary cache. The outer Go command can still use its normal build cache. Full coverage collection also includes the backend summary and JSON records. Implementation/test paths are portable and machine-readable; referenced test declarations are checked, not automatically executed. Actual run results, sanitizer skips/failures and artifact evidence remain in [verification results](verification-results.md). A test reference is not a new pass claim.\n\n")
	out.WriteString("For each increment, update current scope, remaining work, frontend status and evidence together, run the affected differential and applicable native-safety gates, then refresh this generated document. Promotion to supported requires review against the whole goal, not merely a passing fixture. Fixed ID and goal fingerprints gate silent removal, substitution or narrowing. New or revised goals require a catalog-version change with old/new denominators recorded; do not rebase historical percentages silently. Tests check bookkeeping, not semantic completeness.\n\n")
	for _, target := range progress.Targets {
		fmt.Fprintf(&out, "## %s output checklist\n\n| ID / planned goal | Backend | Source | Current scope / remaining work | Test references |\n| --- | --- | --- | --- | --- |\n", target.Target)
		for _, row := range target.Capabilities {
			var refs []string
			for _, e := range row.Evidence {
				refs = append(refs, fmt.Sprintf("[%s](../%s)", e.Test, e.Path))
			}
			if len(refs) == 0 {
				refs = []string{"None; planned"}
			}
			remaining := row.Remaining
			if remaining == "" {
				remaining = "None for this goal."
			}
			fmt.Fprintf(&out, "| `%s`: %s | %s | %s | %s Remaining: %s | %s |\n", row.ID, markdownCell(row.Goal), row.Status, row.SourceStatus, markdownCell(row.Scope), markdownCell(remaining), strings.Join(refs, "; "))
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func markdownCell(s string) string {
	return strings.NewReplacer("|", "\\|", "\n", " ", "\r", " ").Replace(s)
}

// Unlike the full report this schema contains no fixture pass, coverage or
// toolchain-verification fields: fast collection has not measured any of them.
func formatProgress(format string, syntax syntaxProgress, backends backendProgress) ([]byte, error) {
	switch format {
	case "markdown":
		return []byte(progressMarkdown(syntax, backends)), nil
	case "json":
		r := struct {
			Metric           string          `json:"metric"`
			GoSyntaxProgress syntaxProgress  `json:"goSyntaxProgress"`
			BackendProgress  backendProgress `json:"backendProgress"`
		}{"Declared capability progress; no execution or coverage measurement", syntax, backends}
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return nil, err
		}
		return append(data, '\n'), nil
	default:
		return nil, fmt.Errorf("unknown format %q", format)
	}
}
