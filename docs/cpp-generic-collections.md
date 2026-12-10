# Generic collection callbacks and folds

Named generic value functions can use constrained callbacks in owning-array
algorithms, including generic accumulators in `reduce` and `reduceRight`:

```ts
function last<T extends comparable>(accumulator: T, value: T): T {
  return value
}

function latest<T extends comparable>(values: Array<T>, fallback: T): T {
  return reduce(values, last<T>, fallback)
}
```

The [standalone example](../examples/generic-collections.kirsrc) combines an
owning-string fold and an integer-key sort, returning 42.

## Accumulators, captures and nullness

Owning-array folds prove accumulator values against the enclosing function's
constraints. The proof recurses through fixed arrays, owning arrays, comparable
structural records and callback parameter/result slots. An unconstrained
parameter does not supply that proof. Undeclared parameters, resource owners
and lifetime-bearing references remain rejected. Concrete accepted profiles
keep their existing policies.

For example, an accumulator can be `[2]T`, `Array<T>`, `{ value: T, count: int64 }`
or `(value: T) => T` when `T` has sufficient value bounds. The callback must
return exactly the accumulator type. Indexed folds receive the original
`int64` input index, including during reverse iteration. Empty folds return
the eagerly evaluated initial value without invoking the callback. [Earlier checked operands](cpp-argument-context.md) can establish the context
for a later owning-array literal, including an empty initializer. Without that
evidence, use explicit type arguments or an already typed `Array` value.

KIR's explicit callback environments also check captured values against the
enclosing function's loop-value proof. [Anonymous functions in generic declarations](cpp-generic-arrows.md)
retain lexical type parameters through synchronous immutable captures, aliases
and defaults. Named generic functions and
[scoped references](cpp-symbolic-function-references.md) also remain available.
Escaping or mutable generic environments remain separate work.

Dynamic algorithms still require structural evidence that the callback is
non-null: a function reference, a conditional with non-null branches, or a
coalescing expression with a non-null side. A callback parameter alone does not
establish this.

Checked [immutable callback values](cpp-callback-proofs.md) keep non-null
evidence through aliases and value captures without losing lexical generic
arguments or changing the actual saved pointer.

An explicit fallback makes a reusable generic API possible:

```ts
function first<T extends comparable>(accumulator: T, value: T): T {
  return accumulator
}

function fold<T extends comparable>(
  values: Array<T>, callback: (a: T, value: T) => T, seed: T
): T {
  return reduce(values, callback ?? first<T>, seed)
}
```

No dynamic-algorithm trap, silent element skipping or assumed callback
nullness is introduced. Existing fixed-array callback checks remain in place.

## Generic sorting contracts

Both fixed and owning arrays accept keys whose result is an enclosing
`integer`, `signedInteger` or `unsignedInteger` parameter. Boolean and byte-string
keys retain their concrete profiles. `comparable`, `number` and `floating`
bounds do not establish a supported integer key.

```ts
function identity<T>(value: T): T { return value }

function byValue<T extends integer>(values: Array<T>): Array<T> {
  return toSortedBy(values, identity<T>)
}

function compare<T extends signedInteger>(left: T, right: T): T {
  return left < right ? T(-1) : (left > right ? T(1) : T(0))
}

function ordered<T extends signedInteger>(values: [4]T): [4]T {
  return toSorted(values, compare<T>)
}
```

Comparator results need a signed-integer proof. An unsigned, general integer,
floating or merely comparable parameter is insufficient. Existing exact
callback arity, element type and result-shape checks remain independent of
that proof. Sorting preserves the existing stable order and bounded index-run
merge contract; no user comparator is passed to `std::sort`. Fixed-array key
sorting continues to sort cached integer/boolean/string keys. Fixed find and
sort emitters materialize callback pointers before null checks, retaining the
checks while avoiding GCC dependent-lambda address warnings.

## Representation and costs

Frontend and KIR validation both check sorting result bounds. KIR checks fold
accumulators and explicit captures with the enclosing function rather than an
empty constraint scope. Existing templates, capture-free adapters and ordinary
value storage execute the result; no new opcode, runtime type dictionary,
closure allocator or manual memory-management mode is introduced.

Inputs and seeds retain snapshot/value semantics. Per-iteration values
materialize `vector<bool>` proxies before callback invocation. Owning string
and array accumulators can copy and allocate on every iteration. In particular,
an append-by-value fold can take quadratic copying work; this feature does not
promise an in-place builder, allocation bounds or improved throughput.
`Array<Array<T>>` storage, resource accumulators, generic source closures, public
native templates and public dynamic-array ABI remain separate work.

## Verification

`TestCPPFrontendGenericCollections` checks deterministic KIR transport and
compares 1,280 input pairs across twelve integer, boolean, floating and string
families with handwritten generic Go. Lengths range from zero through four.
Each type exposes seven complete owning arrays, twelve scalar/fixed-pair/find
values and eight metrics. Arrays include map, filter, fixed/dynamic/empty
flatMap chunks and an owning-array accumulator. Scalar, record, fixed-array,
owning-array and function-value accumulators compose with indexed predicates,
presence/default values, explicit fallback callbacks and module re-exports.
Floating copies preserve exact NaN payload/sign and signed-zero bits; strings
preserve every byte, including embedded NUL and non-ASCII bytes.

Eight integer families add full fixed/dynamic key-sort results; four signed
families add full fixed/dynamic comparator-sort results, compared with Go's
stable sort. Thirty-two additional reached/unreached, empty/nonempty rows check
eager seeds, forward/reverse indices and wrapping arithmetic: trace `12331233`
with eight calls for reached nonempty folds, `1212` with four calls for reached
empty folds, and zero otherwise.

Twenty-three compiler inputs cover seven accepted graphs and sixteen normally
rejected cases. Independent KIR tests check contextual accumulator/capture
proofs, sorting bounds, unknown parameters, resources and callback nullness.
Koichiro precedes C++ compilation. Generated workloads and compiler input paths
run under ASan/UBSan and full Valgrind; LSan requires a working independent leak
control. Executed modes, durations and availability are recorded in
[compiler verification](koichiro-compiler-verification.md).

A [copyable structural record](cpp-copy-records.md) containing owning arrays
and function fields can serve as a generic accumulator. The callback copies
and returns that value. [Nested owning-array storage](cpp-nested-owning-arrays.md)
also admits such records as elements under independent recursive copy proofs.
