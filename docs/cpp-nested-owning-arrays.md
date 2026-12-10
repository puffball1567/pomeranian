# Nested owning arrays and callable elements

Hosted `Array<T>` can store recursively copyable owning arrays, fixed arrays,
structural records and capture-free function values. Inner buffers belong to
their enclosing values. Copying an outer array also copies its inner arrays;
updating a selected inner value does not change any original buffer.

```ts
function identity<T>(value: T): T { return value }

function cloneRows<T extends comparable>(rows: Array<Array<T>>): Array<Array<T>> {
  return map(rows, identity<Array<T>>)
}

function result(): int64 {
  const rows: Array<Array<int64>> = [[20, 22], []]
  const copy = cloneRows(rows)
  const changed = arrayWrite(arrayRead(copy, 0).value, 0, 99).value
  const modified = arrayWrite(copy, 0, changed).value
  return arrayRead(arrayRead(rows, 0).value, 0).value
       + arrayRead(arrayRead(rows, 0).value, 1).value
}
```

The original still contains 20 and 22. The [standalone example](../examples/nested-owning-arrays.kirsrc)
additionally stores nullable callbacks and records containing owning arrays,
checks the changed copy and returns 42.

## Storage and operations

The existing construction, append, checked read/write, concat, reverse, slice,
splice, pop/shift/remove, map/filter/flatMap, folds, predicate find and keyed
sorting operate on the newly supported storage shapes. These operations keep
normal snapshot and copy semantics. A function element remains a capture-free
pointer; use a proven non-null fallback before invoking an optional element.
An unsuccessful checked read or extraction supplies the ordinary zero value:
empty nested arrays, zero scalar fields and null function fields.

| Element shape | Storage/copies | Value search/equality |
| --- | --- | --- |
| Scalar/string or comparable fixed-array/record | Supported | Existing comparability rules |
| Owning array, including nested rows | Supported recursively | Use a predicate; owning arrays are not comparable |
| Record containing owning-array/function fields | Supported recursively | Use a predicate; copying does not imply comparability |
| Capture-free function value | Supported with checked parameter/result slots | Use a predicate; no function-pointer identity contract |
| Owner, lexical reference, map, task, channel, shared/native capability | Rejected in this storage profile | Not enabled |

`includes`, `indexOf` and `lastIndexOf` require a separate recursive
comparability proof. This is checked in the frontend and independently in
KIR, including unused generic bodies. A generic scalar `Array<T>` search
therefore needs a suitable bound, such as `T extends comparable`. A predicate
can inspect a supported property of noncomparable elements. Default sorting
does not invent aggregate ordering; use a supported scalar key or signed
comparator. Existing stable traversal, callback index and non-null callback
checks remain in force.

## Generic and memory boundaries

Nested symbolic leaves need numeric, integer, signed/unsigned, floating,
ordered or comparable bounds. Unknown parameters cannot hide resource storage,
even in empty literals or otherwise unused functions. Existing root element
parameters retain their separate substitution policy. Function parameters,
results, locals, expressions and type arguments participate in the storage
proof. Array and callback types remain invariant after substitution.

The storage traversal has a depth budget; source type parsing and fixed-array
shape limits also retain their existing checks. Concrete element leaves remain
the twelve integer/boolean/float/string families. Complex element leaves,
capabilities, public container ABI and freestanding allocation remain outside
this extension. A fixed or dynamic flatMap chunk contributes exactly its
immediate elements. [Explicit flat depths](cpp-dynamic-flat.md) flatten
declared fixed/owning layers independently of the chunk operation.

C++ uses existing value records, `std::vector` storage and function pointers.
There is no new KIR opcode, shared backing-buffer identity, tracing collector,
manual lifetime operation or unchecked alias into a container. Ordinary
copies may allocate; repeated value-copy append loops can copy quadratically.
This feature establishes no throughput or bounded-allocation guarantee.

## Verification

`TestDynamicNestedStorageAndTransport` checks recursive storage, declared copy
bounds, nested capability rejection, depth limits and deterministic KIR
encode/decode/C++ emission. `TestDynamicSearchComparabilityProof` separately
checks generic value-search bounds.

`TestCPPFrontendNestedStorage` compares 512 input pairs across twelve types
with handwritten generic Go: 256 boundary pairs covering each boundary seed
in both positions and 256 seeded random pairs. Each type exposes twelve full
record arrays, six extracted records, eight nested-array collections, all
projected values and callback-presence flags, a direct callback-array fallback,
eight metrics and seven status flags. Float copies preserve exact NaN
payload/sign and signed-zero bits; strings retain every byte. Sixteen effect
rows check nested literal evaluation, indexed filter calls and independent
inner/outer mutations. Twenty-four compiler inputs cover six accepted and
eighteen normally rejected sources. Twelve additional
[reviewable boundary inputs](../internal/cppfrontendtest/testdata/nested_storage_boundaries.json)
check compact type closers, splice, resource nesting, concrete value search
and rejection of capturing-callable storage. Executed native modes and results appear
in [compiler verification](koichiro-compiler-verification.md).
