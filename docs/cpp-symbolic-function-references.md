# Scoped generic function references

A constrained generic function can create a reference to another generic
function using its own type parameters:

```ts
function identity<V>(value: V): V { return value }

function factory<T extends comparable>(): (value: T) => T {
  return identity<T>
}

function inferredFactory<T extends comparable>(): (value: T) => T {
  const callback: (value: T) => T = identity
  return callback
}

function result(): int64 {
  return factory<int64>()(inferredFactory<int64>()(42))
}
```

The enclosing function supplies the scope and copy-value proof. Its type
parameters must be declared and sufficiently constrained for both the callback
value ABI and the referenced function's bounds. For example, `T extends
signedInteger` can instantiate a referenced `V extends integer`; `T extends
comparable` cannot. An unconstrained `T` does not establish a copy-value proof,
even when it appears only in a zero-length array or an unused type argument.

## Inference and composition

Explicit arguments, complete contextual callback types and
[trailing type defaults](cpp-type-parameter-defaults.md) can resolve the target's
arguments using enclosing parameters. Callback context includes its result.
Missing inference evidence still rejects; an enclosing `T` is not implicitly
chosen for an unrelated target parameter. Direct calls do not infer a generic
reference from later operands.

Substitution recurses through fixed arrays, owning arrays, copyable
structural records and nested callbacks. References can be stored in locals
and fixed arrays, returned, selected by a conditional, coalesced with a typed
null callback, passed to fixed-array algorithms and used as higher-order
factories. Source imports/re-exports keep the defining function identity and
constraints. Explicit callback type arguments and dependent defaults compose
with the same rules.

Concrete specializations retain their existing value profile. Symbolic
arguments use the recursive copyable-slot profile described in
[generic callback APIs](cpp-generic-callbacks.md). [Symbolic records containing
callbacks or owning arrays](cpp-copy-records.md) also use that recursive copy
proof, independently of equality. Resources, references and other
capabilities remain excluded, including phantom arguments absent from the
callable's parameter and result types. Mutable-borrow callback adapters,
generic rest function values, generic overload groups, capturing generic
closures, foreign callback ABI contracts and public native templates remain
separate work.

## Representation and ownership

KIR retains the existing `function-ref` opcode and type arguments. Enclosing
parameter references remain canonical scoped types in transport; private
frontend constraint tags do not escape. Validation checks caller scope and
constraints independently of the referenced function's own parameter names.

C++ emits the existing capture-free value-ABI lambda inside the enclosing
template. Instantiating that template produces an ordinary concrete function
pointer. This is static specialization, not a runtime polymorphic function
value. The adapter owns argument snapshots and forwards them according to the
referenced function's inferred read-borrow or value/consume contract; it never
returns a borrow of a local callback variable. Returning a callback from the
generic factory therefore introduces no environment lifetime.

Fixed-array algorithms materialize the callback pointer in a local before
checking nullness. This retains the existing null guard and avoids GCC
`-Waddress` errors when a dependent lambda is specialized inside a template.

No runtime type dictionary, `std::function`, closure allocator, garbage
collector or manual memory-management operation is introduced. Ordinary
owning string/array copies can still allocate. Code size, inlining and copy
removal remain compiler and measurement concerns.

## Verification

`TestCPPFrontendSymbolicReferences` checks stable KIR transport, then compares
1,280 input pairs across twelve integer, boolean, floating and string families
with handwritten generic Go. Twenty-four complete values per type give
368,640 value observations per active native mode. Four additional
wrapping-arithmetic values for each of eight integer widths add 40,960
observations, for **409,600** in total. Explicit/contextual arithmetic references
and a referenced generic runner check signed/unsigned-to-integer constraint
forwarding and all-width wrapping boundaries. Float copies retain exact NaN
payload/sign and signed-zero bits; strings retain all NUL/non-ASCII bytes.
The matrix exercises explicit/contextual references, higher-order and returned
factories, fixed/owning arrays, comparable record slots, defaulted type
arguments, conditional/coalesced values, independent copies and module exports.

Sixteen reached/unreached effect rows check trace `12435163` with eight calls
when reached and zero when unreached. Twenty-five compiler inputs cover seven
accepted source graphs and eighteen normally rejected cases. Independent KIR
tests check declaration scope, recursive copy proofs, phantom arguments,
constraint forwarding, mutable-borrow rejection and deterministic transport.

Koichiro runs before C++ compilation. Generated programs and compiler
success/rejection paths run under ASan/UBSan and full Valgrind; LSan requires a
working independent leak control. Executed modes, durations and availability
are recorded in [compiler verification](koichiro-compiler-verification.md).
