# Native record library APIs

Native C++ library functions can accept and return structural records with
portable public field names. Fields may be fixed-width integers, booleans,
owning strings, nested records, fixed arrays of public values or supported
capture-free callbacks. Empty records and zero-length arrays are supported.

```ts
type Packet = { name: string; values: [3]int64 };

export function Transform(packet: Packet): Packet {
  packet.name += "!";
  packet.values[0] += 1;
  return packet;
}
```

The [library driver](cpp-source-driver.md) generates a self-contained C++20
header. With the namespace `sample`, a separately compiled client can write:

```cpp
#include "library.hpp"

using Packet = sample::types::functions::Transform::Parameter0;
using Result = sample::types::functions::Transform::Result;

int main() {
  Packet packet{};
  packet.name = "sample";
  packet.values = {1, 2, 3};
  Result result = sample::Transform(packet);
  return result.name == "sample!" && result.values[0] == 2
      && packet.values[0] == 1 ? 0 : 1;
}
```

## Public type naming

When any exported signature contains records, the header declares
`types::functions::<ExportName>::Result` and `Parameter0`, `Parameter1`, etc.
for all exports. These aliases follow the full concrete signature, including
array shapes. A void result has a `void` alias. Source-only defaults are not
emitted as C++ default arguments.

Record definitions live under `types::records` with deterministic structural
identifiers. Clients should use the function aliases rather than spell these
generated identifiers. Equal record shapes within one library namespace share
the same C++ type. Field names are preserved, while declaration order follows
canonical name order, not source order. The private compiler slots are not
exposed. Records used only inside function bodies do not enter the header.

The native export name `types` is reserved only in libraries exposing records.
Public fields must satisfy the existing portable public-name contract: ASCII
identifiers beginning with a letter, without double underscores or C++20/Go
keywords. Invalid public field names are rejected, not silently renamed.
Private source records retain their existing broader field-name rules.

## Value and ownership contracts

Public and private records are distinct types. Generated adapters transfer each
field explicitly, recursively handling record arrays. There are no layout
casts, pointer reinterpretations, borrowed dangling views or manual releases.
The wrapper owns its by-value input and moves owned strings through the
adapters. Passing an lvalue still copies the public value first. Returned
records and subsequent copies own independent string buffers.

The adapters add field traversal and temporary values; string values retain
their normal allocation/copy costs. No zero-copy, benchmark speedup or strict
stack/WCET claim is made. Existing aggregate size limits remain in force.
Native equality is generated only for records whose fields support the source
value-equality contract; callback-containing records do not gain equality.

Consumer and implementation require compatible C++ ABIs, standard libraries
and build settings. Field order, padding and generated identifiers do not form
a stable wire format or portable C ABI. Public record types from different
library namespaces are distinct, even if their shapes match. Rebuild consumers
when public shapes change.

## Boundaries

- `export c` still rejects records, including empty records and record arrays.
  Scalar C exports can coexist without native records appearing in the C header.
- A record may contain an ordinary [native callback](cpp-library-callbacks.md).
  A callback whose own parameters/results contain records remains rejected:
  its native pointer ABI cannot use field-by-field adapters without a separate
  callback bridge and lifetime contract.
- Native class identities, constructors, resource owners, pointer/reference
  fields and automatic import of arbitrary C++ record declarations are not
  added. Existing C++ binding-catalog restrictions remain unchanged.
- The retained Go emitter rejects public record library output. This feature
  does not restore the abandoned language-level Go output route.

## Verification

The native client is compiled separately and includes the public header first.
Tests compare record transformations, nested arrays, callbacks in records,
empty shapes, defaults, arrows, lvalue copies, moved values and exact byte
strings to independent handwritten Go. Separate collision tests exercise
public fields/functions named `std` and functions named like generated
adapters. Invalid field names, C ABI records and record-bearing callbacks are
rejected. Successful and rejected compiler inputs also undergo memory checks.

Executed configurations and results are recorded in
[compiler verification](koichiro-compiler-verification.md).
