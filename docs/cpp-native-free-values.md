# Ownerless native value and reference calls

Ordinary C++ free functions and static methods can exchange owning source values
through exact native rvalue inputs and four reference-result categories. A native
class owner argument is optional. References stay inside the adapter; callers
receive independent values.

```ts
import cpp { TextMove, Store, GlobalMove, GlobalRead, Clear } from "free_values";

function result(): int64 {
  const input = "answer";
  const copied = TextMove(input);
  Store(input);
  const saved = GlobalMove();
  assert(GlobalRead() == input);
  Clear();
  assert(input == copied);
  assert(input == saved);
  return 42;
}
```

`GlobalMove` returns native `std::string&&`. Its `rvalue-ref-copy` adapter copies
through a const string reference, preserving the library's global string. It
does not silently move storage merely because the native result is an rvalue
reference. Copies remain valid after `Clear` releases that native storage.

## Input profiles

| Source input | Exact native parameter | Explicit mode |
| --- | --- | --- |
| Scalar, nominal enum or bounded fixed array | `T&&` | `rvalue-ref` |
| Scalar, nominal enum or bounded fixed array | `const T&&` | `const-rvalue-ref` |
| Owning `string` | `std::string&&` | `string-rvalue-ref` |
| Owning `string` | `const std::string&&` | `string-const-rvalue-ref` |
| Owning `string` | `const std::string_view&` | `string-view-const-ref` |

These extend existing value/const-reference/string/view/buffer modes. Borrowed
inputs require an explicit trusted `noEscape` promise. Native calls receive
independent wrapper-local values; changing an rvalue snapshot cannot change the
source variable. Native owner arguments retain their separate consumption rules.
The bounded [snapshot profile](cpp-native-snapshot-arguments.md) does not admit
resources, dynamic containers, records or complex numbers;
its eight-dimension/4096-slot budget is unchanged.
[Owning string-array snapshots](cpp-native-string-arrays.md) are admitted,
including copies of reference results that leave native backing strings intact.

## Copy-result profiles

| Exact native result | Explicit mode | Lifetime |
| --- | --- | --- |
| `const T&` | `const-ref-copy` | `until-copy` |
| `T&` | `ref-copy` | `until-copy` |
| `T&&` | `rvalue-ref-copy` | `until-copy` |
| `const T&&` | `const-rvalue-ref-copy` | `until-copy` |

The additional mutable/rvalue modes accept bounded snapshots or an owning source
string. Existing wider const-reference value-copy profiles remain compatible.
Native string/view by-value results retain `string-value` and `string-view-copy`.
View copies materialize byte lengths before input snapshots are destroyed and
handle default empty views without reading null storage.

A zero-argument function may copy independently live static/global storage. It
does not need `noEscape`, which describes input borrowing; it still requires
an explicit result mode and `until-copy` validity. Discovery derives input
borrowing from actual parameters. Instance methods and native owner arguments
retain their existing mandatory nonescape rules. Result kind, constness,
nonthrowing signature, public/static access and overload selection remain
native compiler checks. Unselected references are not inferred.

The adapter cannot repair a reference that is already dangling when the native
callee returns, such as a reference into a destroyed by-value parameter. C ABI
references, free receiver-discard modes and mutable lvalue input aliases do not
gain support. No source reference variable, allocator, refcount or manual memory
release operation is introduced. Ordinary imports remain reviewed external
contracts, not a proof of arbitrary library implementations.

See the [API](../examples/native-free-value-calls/api.hpp),
[selection plan](../examples/native-free-value-calls/selections.json),
[CLI source](../examples/native-free-value-calls/main.kirsrc) and
[executed verification](verification/native-free-value-calls.md).

The explicit [view-reference profile](cpp-native-view-references.md) also covers
all four string-view reference result categories and mutable/const view rvalue
inputs. Until-copy validity and input nonescape remain independent contracts.
