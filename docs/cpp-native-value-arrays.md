# Native fixed-array values

C++ imports can exchange `std::array<T, N>` as Pomeranian fixed arrays `T[N]`.
Elements are bool, fixed-width integers, float, double, nominal native enums or owning strings;
nested arrays and zero-length arrays retain their exact shape. Copies are
independent values with automatic destruction. Array elements are stored inline;
string byte buffers can allocate independently. See the
[owning string-array boundary](cpp-native-string-arrays.md).

```ts
import cpp { FromArray, ReadU64, Replace, FreeTake } from "arrays";

function result(): int64 {
  let value = FromArray([uint64(40), uint64(1), uint64(1)]);
  const saved = ReadU64(value);
  Replace(value, [uint64(0), uint64(0), uint64(0)]);
  const changed = FreeTake(value);
  assert(changed[0] == uint64(0));
  return int64(saved[0] + saved[1] + saved[2]);
}
```

The saved array survives both native mutation and owner consumption. See the
[public source](../examples/native-value-arrays/main.kirsrc),
[header](../examples/native-value-arrays/api.hpp) and
[selection plan](../examples/native-value-arrays/selections.json).

## Signature mapping

| Native declaration position | Source boundary |
| --- | --- |
| `std::array<T, N>` parameter | Independent value snapshot |
| `const std::array<T, N>&` parameter | Native call borrows a wrapper-local value snapshot |
| `std::array<T, N>&&` parameter | Mutable rvalue reference to an independent wrapper snapshot |
| `const std::array<T, N>&&` parameter | Const rvalue reference to an independent wrapper snapshot |
| `std::array<T, N>` result | Array value; no result projection field required |
| `const std::array<T, N>&` result | `const-ref-copy`, `until-copy` |
| `std::array<T, N>&` result | `ref-copy`, `until-copy` |
| `std::array<T, N>&&` result | `rvalue-ref-copy`, `until-copy` |
| `const std::array<T, N>&&` result | `const-rvalue-ref-copy`, `until-copy` |

The [reference projection contract](cpp-native-reference-results.md) still
applies. Result reference category and receiver/owner-argument consumption are
independent. Copying a mutable reference does not create a mutable source alias.
A by-value result remains by value; it is not reinterpreted as a reference.

Constructors, methods and owner-argument free/static functions use the native
object profile. Ordinary nonthrowing C++ free value functions also retain their
existing value-call path. Native signatures are checked by actual C++ function
or member pointers and constructor traits. Methods/factories/owner-argument
functions retain the existing trusted, nonthrowing, nonescaping contracts.
Input arrays permit value, const-reference, mutable-rvalue and const-rvalue
passing. Native rvalue calls do not change caller arrays or consume source
values. Mutable lvalue references remain unsupported by this profile. See
[argument categories](cpp-native-snapshot-arguments.md).

## Supported shapes and limits

The snapshot profile admits at most **8 dimensions**, with each extent in
**0..4096** and at most **4096 scalar/enum/string leaf slots**. Empty dimensions count as one slot for this
shape budget, preventing an empty outer array from admitting enormous inner
template types. Type validation parses
nested array spellings iteratively. These are interchange limits, not a total
program stack/WCET guarantee or a freestanding audit.

The profile excludes resource handles, records, callbacks, complex numbers,
dynamic containers and reference/pointer leaves, even inside an empty array.
String leaves own their bytes; copying an array copies its string values and
can allocate. The shape budget is not a bound on byte allocation. No new
reference count, allocator or native-class clone is introduced.

Header discovery resolves `std::array` aliases in their declaration scope,
retains exact extents and recursively validates element types. Constant extents
must have canonical decimal spellings in the resolved Clang inventory. Arbitrary
C++ constant-expression evaluation and general template discovery are separate
work. Native enums retain nominal identity; matching integer widths do not make
an enum array an integer array.

Actual `volatile` qualifiers remain unsupported by this profile. A user-defined
type or namespace containing `volatile` within an identifier is not a qualifier.
C arrays, spans and arbitrary class templates are not silently mapped to
`std::array`. Existing C buffer/span adapters keep their own explicit contracts.

## Lifetime and verification

A copied reference must remain valid until the adapter finishes copying it.
An external function returning an already-dangling reference cannot be repaired
by this boundary. Argument snapshots do not retain caller array identity; the
native function may not store their addresses beyond the call.

The standard-library matrix binds actual engaged
`std::optional<std::array<int64_t, 3>>` instances, copying all four reference
categories before reset or release. It does not infer arbitrary optional state
preconditions. See the [executed verification](verification/native-value-arrays.md)
for native/Go comparisons, Koichiro scope and completed memory modes.
