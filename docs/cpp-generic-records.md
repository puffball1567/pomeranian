# Generic record parameters and results

Named generic functions can accept and return structural records containing
type parameters. Nested records, fixed arrays of records and record fields
containing fixed arrays are supported. Each symbolic record's fields must be
provably copyable values: numeric, `ordered` or `comparable` constraints
provide that proof. Strings retain automatic owning value semantics.

```ts
function pair<T extends comparable, U extends comparable>(a: T, b: U): {
  first: T, second: U
} {
  return { first: a, second: b }
}

function swap<T extends comparable, U extends comparable>(p: {
  first: T, second: U
}): { first: U, second: T } {
  return pair(p.second, p.first)
}

function result(): int64 {
  const original = pair(20, 22)
  let copy = swap(original)
  copy.first += original.first
  return copy.first
}
```

Inference recursively matches exact canonical field names and array shapes.
Every occurrence of a parameter must infer the same type. Explicit type
arguments, constraint forwarding, source imports/re-exports, value-parameter
defaults and concrete contextual function values use the same substitution.
Ordinary direct calls still do not infer type arguments from result context.

Equality and inequality recursively use the declared comparability proof.
For floating fields, NaNs remain unequal and signed zeros compare equal;
copying and returning a float does not normalize its representation. Arrays
and records retain value-copy semantics. Changing a function's parameter
snapshot, a returned record or a nested array does not change the caller's
original value. No manual memory operations or lifetime annotations are needed.

## C++ representation

Private records with the same canonical field names share one class template.
Each field's complete C++ type is a template argument. Substituting a generic
record and emitting the equivalent concrete record therefore produce the
same C++ type, including nested records and arrays. Calls need no runtime
type dictionary, conversion object or field-by-field boundary adapter.
Different field names or field types remain distinct types. Canonical field
order and object storage are unchanged; ordinary source value copies still
occur where required by the program.

A comparable parameter can itself be a fixed array or record. The
[aggregate value example](../examples/generic-record-values.kirsrc) combines
an integer array and a nested owning string, copies the pair through a generic
record parameter and changes the copy while preserving the original.

Generated public library records retain their existing concrete names and
readable fields. Their existing public/private adapters remain in place.
This change does not publish generic C++ templates or establish a C ABI for
records. It does not add generic record declarations or generic type aliases.

An unconstrained field may hide an owner and is rejected even when all current
calls use integers. Resource owners/references and capability fields remain excluded.
[Owning arrays and callback fields](cpp-copy-records.md) can be combined with
symbolic fields under a recursive copy proof; they do not establish equality. Direct generic values and existing array element positions
keep their separate ownership rules; their accepted scope is not broadened.
[Whole symbolic aggregate arguments](cpp-aggregate-generics.md) can also be
forwarded to opaque comparable parameters when every leaf has sufficient
constraints. Dependent record type defaults use the copy proof and separately check any
declared constraint.
Record comparison likewise requires sufficient constraints in the declaration,
including otherwise unused functions.

## Verification

`TestCPPFrontendGenericRecords` compares 1,280 input pairs across twelve
integer, boolean, floating and string types with handwritten generic Go.
Each type exposes sixteen complete values and four equality flags. The matrix
checks construction, swap, inference, repeated/mixed type arguments, nested
record/array updates, unchanged originals, defaults, callbacks and source
re-exports. Floating copies compare exact bits, including NaN payloads and
signed zeros; strings compare complete bytes, including embedded NUL and
non-ASCII text. There is no arithmetic NaN normalization in this copy test.

Sixteen additional native rows observe left-to-right record arguments and
generic callback dispatch with trace `12354` and five calls; unreached paths
make zero calls. Compiler acceptance/rejection cases and related layout,
owning-record and separate-library regressions are recorded in
[compiler verification](koichiro-compiler-verification.md).
