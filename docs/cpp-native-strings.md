# Native owning strings and string views

Native C++ constructors, methods and owner-argument free/static functions can
exchange source `string` values with `std::string` and `std::string_view` APIs.
The source receives owning byte strings; native references and views remain
inside the adapter. Embedded NUL and arbitrary byte sequences retain their
length and contents.

```ts
import cpp { Create, ReadText, WriteValue, FreeTake } from "text";

function result(): int64 {
  let value = Create("answer");
  const saved = ReadText(value);
  WriteValue(value, "changed");
  const copied = FreeTake(value);
  assert(saved == "answer");
  assert(copied == "changed");
  return 42;
}
```

See the [public source](../examples/native-string-values/main.kirsrc),
[header](../examples/native-string-values/api.hpp) and
[selection plan](../examples/native-string-values/selections.json).

## Explicit native modes

| Position | Native type | Mode |
| --- | --- | --- |
| Parameter | `std::string` | `string-value` |
| Parameter | `const std::string&` | `string-const-ref` |
| Parameter | `std::string_view` | `string-view` |
| Parameter | `std::string&&` | `string-rvalue-ref` |
| Parameter | `const std::string&&` | `string-const-rvalue-ref` |
| Parameter | `const std::string_view&` | `string-view-const-ref` |
| Parameter | `std::string_view&&` | `string-view-rvalue-ref` |
| Parameter | `const std::string_view&&` | `string-view-const-rvalue-ref` |
| Result | `std::string` | `string-value`, no result lifetime field |
| Result | `std::string_view` | `string-view-copy`, `until-copy` |
| Result | Mutable/const `std::string&` or `std::string&&` | The matching [reference-copy mode](cpp-native-reference-results.md), `until-copy` |

Arguments enter independent owning wrapper snapshots. `string-value` moves
that snapshot into the native value argument; it does not move the caller's
source string. Const-reference/view arguments borrow only the snapshot during
the nonescaping call. Native owner arguments and receiver qualifiers retain
their separate borrow/mutation/consume rules.

All four string reference-result modes explicitly copy through a const string
reference. In particular, an rvalue reference result must not silently move
from a still-borrowed owner's string or alter native destruction state under a
copy contract. Value results retain normal C++ return/move behavior. A view
result is copied using its explicit byte length before snapshots or owners
release. An empty view returns an empty string without dereferencing its data
pointer, including a default view whose pointer may be null.

Native methods and owner-argument functions keep the existing trusted,
stateful, nonthrowing, nonescaping contract. Actual native signatures and
constructor exception traits are checked by C++. Ordinary hosted source-string
allocation/copy behavior is retained; nonthrowing native declarations do not
prove allocation success or provide recoverable allocation-failure handling.
Reference/view lifetimes remain reviewed external promises. An already-dangling
native reference or view cannot be repaired by copying afterward.

## Header discovery

Target-side `std::string`/`std::string_view` probes supply canonical type identity,
including the selected standard-library ABI and inline namespaces. Matching
class names, wide strings, custom traits/allocators and arbitrary similar types
are not accepted as those probes. Aliases retain their declaration scope.

A native string by-value result is mapped to `string-value`. References require
an explicit copy selection; views require explicit `string-view-copy` and
`until-copy` fields. Discovery derives string parameter modes from exact native
value, const-reference, string rvalue-reference and view signatures. Overload selection can specify
`parameterPassing` where several signatures share source type `string`.

Mutable string-reference inputs, mutable lvalue string-view inputs,
C strings/buffers and exception translation keep their
separate profiles or remain unsupported by this native object profile.
Strings are not added to the trivial [fixed-array snapshot profile](cpp-native-value-arrays.md).
Source arrays/records of strings retain their existing owning value semantics.
There is no new allocator, reference count or user memory-release operation.

See [executed verification](verification/native-string-values.md) for Go/C++
byte comparisons, native destruction, standard-library calls and memory modes.

## Native rvalue and view-reference arguments

`string-rvalue-ref` binds `std::move(snapshot)` to the selected native `std::string&&`
parameter. `string-const-rvalue-ref` uses an explicit `const std::string&&` cast;
it does not promise a move when native code must copy a const string. The source
argument remains an owning value and can be used again. This is distinct from
native owner parameters, whose rvalue-reference modes consume a source owner.

`string-view-const-ref` constructs a length-delimited view of the independent
string snapshot. Its temporary binds to `const std::string_view&` for the full
native call. The callee must retain neither that view object nor its byte storage.
A returned view still requires `string-view-copy` / `until-copy`; it is copied
inside the adapter before the input snapshot is destroyed. Empty and embedded
NUL strings keep their full byte semantics.

The modes apply to native constructors, methods, static factories and functions
with native owner arguments. Exact member/function pointer signatures distinguish
overloads sharing source type `string`. Constructor traits use the actual argument
category; they cannot declare a throwing const-string copy constructor nonthrowing.
Ordinary ownerless functions use the [free-value profile](cpp-native-free-values.md).

See [the runnable example](../examples/native-string-arguments/main.kirsrc),
[overload selection plan](../examples/native-string-arguments/selections.json) and
[argument verification](verification/native-string-arguments.md).

[Ordinary ownerless free/static functions](cpp-native-free-values.md) also support
string mutable/const rvalue and const-view-reference inputs, with copied
reference results and independently live static/global results. Native owner
consumption and source value snapshots retain their separate semantics.

[View reference results](cpp-native-view-references.md) now copy all four native
reference categories through an independent descriptor before copying bytes.
Mutable/const view rvalue inputs extend the string boundary to eight input modes.
These keep source owning-value semantics and do not add persistent source views.
