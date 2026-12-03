# Implementation layout and maintenance boundaries

Split files by responsibility rather than by arbitrary size. New syntax gets
its own lowering and tests; common traversal and execution harnesses are shared.
The legacy Go-to-Nim compiler stays separate from the KIR backend and direct
Kinmokusei adapter. This layout does not imply whole-language implementation.

## Independent native binding catalog

The independent compiler's `internal/cppbindings` package separates native
interface catalogs (`catalog.go`), JSON ambiguity checks (`json_keys.go`) and
named-import resolution (`resolve.go`). See [binding catalogs](cpp-binding-catalog.md)
for the supported named-import boundary. `prelude.go` transports explicit
signatures/contracts to the C++ parser; source bodies are not rewritten.

## Direct checked-frontend adapter

Files under `integration/kinmokusei`:

| Files | Responsibility |
| --- | --- |
| `bridge.go` | Checked frontend entry, declaration identity and function assembly |
| `modules.go` | Checked relative-import metadata boundary and root-only program entry selection; frontend-owned linking/scopes |
| `exports.go` | Checked source public-name/local-declaration mapping validation, per-file identity and duplicate guards; no target ABI inference |
| `global_constants.go` | Eager identity-based scalar constant dependency resolution, typed caching and compiler recursion guards |
| `enum.go` | Checked fixed-width enum/member identities, eager exact-value validation and integer representation lowering |
| `defined_type.go`, `method.go` | Nongeneric defined scalar representations, checked direct value-receiver dispatch and private helper registration |
| `types.go` | Accepted source type/result shapes |
| `expression.go` | Checked expression and direct-call lowering |
| `arrow.go` | Checked const-arrow declaration normalization and capture-free local helper lifting |
| `function_value.go` | Checked callable signatures, resolved function references and indirect calls |
| `function_nil.go` | Context-typed null callback literals and checked null comparisons |
| `generic.go`, `generic_inference.go` | Checked generic calls, structural substitutions, bounded instance reuse and specialization |
| `function_work.go` | Concrete signatures and immutable queued bodies with isolated type/local-function environments |
| `generic_alias.go` | Checked generic-alias expansion metadata and bounded structural resolution |
| `minmax.go` | Checked integer builtin calls and exact extrema folding |
| `generic*_test.go` | Generic differential/failure cases, rejection/expansion boundaries, instance reuse and AST identity |
| `record.go` | Checked structural record types/literals, source field identity and identifier-rooted field paths |
| `value_path.go` | Checked mixed field/index address paths and once-only update operands |
| `constant.go`, `context.go` | Exact constant arithmetic and runtime contextual typing |
| `statements.go`, `assignment.go` | Statement dispatch/bindings and identifier writes |
| `for.go`, `range.go`, `switch.go` | Dedicated syntax normalization and checked case metadata |
| `array.go`, `array_write.go`, `array_range.go`, `unused.go` | Fixed/nested-array expressions, checked identifier-rooted write paths, value-range snapshots and unused-local marking after folding |
| `native_harness_test.go` | Shared handwritten-Go/generated-Go/C++ differential and native-tool harness |
| `failure_harness_test.go` | Shared handwritten/generated Go panic and C++ trap checks |
| `*_test.go`, `testdata/*_oracle.go` | Feature boundaries and independently written Go oracles |

Keep source-name lookup out of emitters: declaration identity must already be
resolved here. Unsupported checked shapes must fail explicitly, not be accepted
by source-text patterns. Never special-case fixture names or input values.

## KIR validation and code generation

Files under `kir`:

| Files | Responsibility |
| --- | --- |
| `ir.go` | Serializable schema, validated encoding/decoding and summaries |
| `validate.go` | Module/signature/intrinsic checks and validation orchestration |
| `validate_statements.go`, `validate_expression.go`, `scalar_types.go` | Statement shapes, expression rules and scalar type/constant rules |
| `control_flow.go`, `switch_validate.go` | Exit-target analysis, structural bodies and switch-specific boundaries |
| `array.go`, `array_validate.go`, `array_emit.go`, `array_update_emit.go` | Fixed/nested-array types/traversal, validation, value/index lowering and staged compound arithmetic |
| `array_path.go`, `array_path_emit.go` | Shared write-path type descent, once-only index staging and reference-preserving nested reads |
| `record.go`, `record_validate.go`, `record_emit.go` | Canonical value-record types, checked construction/field paths and dependency-ordered native value layouts |
| `value_path.go`, `value_path_validate.go`, `value_path_emit.go` | Mixed path schema traversal, target type descent, staged address/read/update emission |
| `function_value.go`, `function_value_emit.go` | Canonical concrete callable signatures, reference/call validation and allocation-free native function-pointer lowering |
| `function_nil.go`, `call_arguments_cpp.go` | Typed nil operations and ordered concrete call-argument lowering with conditional boundaries |
| `value_storage.go` | Recursive callable-storage and cross-target comparability rules |
| `minmax.go`, `minmax*_test.go` | Integer-extrema validation/emission, native effects, eager failures and hosted-body cleanup |
| `function_nil*_test.go`, `native_failure_trace_test.go` | Nullable/zero callback semantics, native safety and shared independent-Go pre-trap trace comparisons |
| `callback_storage*_test.go` | Stored-callback schema/identity, copy/evaluation semantics, pre-trap order and hosted-body cleanup |
| `function_value*_test.go` | Callback schema/identity, effect propagation, differential native ordering and automatic hosted-body cleanup |
| `value_path*_test.go` | Path validation/identity, safety traversal, native effects, pre-trap ordering and hosted selector-owner cleanup |
| `record_test.go`, `record_foreign_test.go` | Record schema/operation boundaries, value execution and stateful native-call sequencing |
| `array_foreign_harness_test.go`, `array_update_failure_test.go` | Shared stateful array comparisons and dedicated pre-trap evaluation-order checks |
| `nested_array*_test.go` | Nested path validation/roundtrip, value-array native contracts, differential and pre-trap checks |
| `ownership.go`, `ownership_validate.go`, `ownership_effects.go`, `owned.go` | Ownership inference, flow/alias checks and concrete hosted storage |
| `emit.go`, `switch_emit_go.go` | Portable Go output and native Go switch lowering |
| `executable.go` | Opt-in hosted scalar-result command drivers and isolated executable symbol remapping |
| `emit_cpp.go`, `emit_cpp_statement.go`, `emit_cpp_expression.go` | C++ module/signatures, statements and expressions |
| `switch_emit_cpp.go`, `runtime_scalar_cpp.go` | C++ switch dispatch and emitted fixed-width arithmetic helpers |
| `foreign_cpp.go`, `foreign_effects.go` | External contract checks and observable call ordering |
| `foreign_c_string.go` | Checked NUL-terminated string arguments and observable wrapper traps |
| `foreign_const_buffer.go` | Fixed scalar array expansion into read-only native pointer and element-count pairs |
| `foreign_string_buffer.go` | Owning string snapshot expansion into read-only native pointer and byte-count pairs |
| `foreign_view_result.go` | Exact native view results copied into owning strings before wrapper snapshot destruction |
| `foreign_reference_result.go` | Exact native const-reference returns materialized as independent supported values |
| `foreign_span_result.go` | Read-only native span results copied into fixed arrays with dynamic length checks |
| `foreign_array_value.go` | Explicit scalar/string array value and const-reference boundary types |
| `foreign_template.go` | Structured scalar/string/array native template types, header dependencies and exact target spelling |
| `foreign_template_specialization.go` | Ordered type/constant specialization arguments and canonical range-checked values |
| `foreign_parameter_passing.go`, `foreign_result_passing.go`, `foreign_span.go`, `foreign_string_view.go`, `foreign_string_parameter.go` | Native argument/result modes, call-scoped views, explicit string arguments and owning string result validation |

Adding a control-flow operation requires auditing every structural consumer:
validation, exit analysis, ownership, memory-policy checks, effect discovery,
summary counts, serialization and both emitters. Use shared case-aware traversal
where appropriate; a new body must not become invisible to safety checks.
Test its composition with existing constructs, not just isolated execution.

Native sanitizer flags belong to test harnesses, not production emitters.
Temporary build caches may be shared within a batch, then must be cleaned.
See `implementation-batches.md` for batch size and full-regression policy.
