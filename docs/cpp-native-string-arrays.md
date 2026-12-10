# Native owning string arrays

C++ `std::array<std::string, N>` maps to Pomeranian `string[N]`. Nested arrays
preserve their exact extents, and empty arrays are supported. Each source value
owns its string bytes; neither an imported reference nor an input snapshot
becomes a persistent source alias.

```ts
import cpp { CreateMove, Read, ReplaceMove } from "strings";

function result(): int64 {
  const input: string[2] = ["hello", "world"];
  let owner = CreateMove(input);
  const saved = Read(owner);
  ReplaceMove(owner, ["changed", ""]);
  assert(input == saved);
  assert(Read(owner)[0] == "changed");
  return 42;
}
```

The [native header](../examples/native-string-arrays/api.hpp),
[declaration selections](../examples/native-string-arrays/selections.json) and
[executable source](../examples/native-string-arrays/main.kirsrc) form a complete
example. From that example directory, generate bindings with
`pomeranian-bindings -plan selections.json -I . > bindings.json`, then supply the generated catalog to `pomec -cpp-bindings <catalog.json>`.
The source driver generates C++; a compatible native toolchain compiles it.

## Calls and ownership

The boundary applies to native constructors, instance methods, functions with
native owner arguments, ordinary free functions and static methods. Header
discovery resolves array and string aliases and checks the selected declaration
with an exact native function/member pointer or constructor trait.

| Native parameter | Catalog mode | Source behavior |
| --- | --- | --- |
| `T` | `value` | Independent owning snapshot |
| `const T&` | `const-ref` | Borrows the independent snapshot during the call |
| `T&&` | `rvalue-ref` | May mutate or move from the independent snapshot |
| `const T&&` | `const-rvalue-ref` | Observes the independent snapshot as a const rvalue |

Here `T` is an admitted fixed string-array shape. Scalar strings keep their own
explicit modes. Existing explicit `array-value` and `array-const-ref` free-call
contracts remain available. Native owner consumption remains separate from
these source value snapshots. Once the wrapper owns its independent snapshot,
it moves that snapshot into a by-value callee to avoid another deep copy;
constructor traits check that same rvalue category. Supplying an array to a native rvalue parameter
does not consume or change the source array.

| Native result | Catalog mode | Required lifetime |
| --- | --- | --- |
| `T` | Default value result | None beyond the returned value |
| `T&` | `ref-copy` | `until-copy` |
| `const T&` | `const-ref-copy` | `until-copy` |
| `T&&` | `rvalue-ref-copy` | `until-copy` |
| `const T&&` | `const-rvalue-ref-copy` | `until-copy` |

Reference adapters evaluate the native call once, bind its result through const
storage and copy the complete array. A returned `T&&` may refer to an existing
owner's fields or a global array: its reference category alone does not permit
silently moving those strings. Copies survive native writes, owner destruction,
consuming calls and release of independently live native backing storage.
Actual `std::move` and `std::forward` specializations can be selected through
structured template arguments; C++ resolves them and checks the exact signature.

## Limits and external contracts

The snapshot limit remains eight array dimensions and 4096 leaf slots. Empty
dimensions count as one for the shape budget, so they cannot hide enormous inner
types. These limits bound the array shape, not string-byte allocation, total
heap/stack usage or execution time. Copying large strings can allocate and takes
time proportional to copied bytes; no extra allocation or refcount layer is
introduced by the adapter itself.

Borrowed inputs require the existing reviewed `noEscape` promise. A result
reference must remain valid through the copy. The adapter cannot repair a
reference into a destroyed callee-local object or prove arbitrary external
library protocols. Native `noexcept` is not recoverable allocation failure.

C linkage, mutable lvalue input references, volatile arrays, string views as
owning array leaves, arbitrary records, resource-handle arrays and dynamic
containers are outside this profile. Pointer/span/inout adapters retain their
existing explicit validation. Imports require hosted metadata; no freestanding
or bounded-byte-storage guarantee is added. Source memory management remains
automatic.

See the [executed verification](verification/native-string-arrays.md) for
handwritten Go/native C++ comparisons, checker scope and memory-tool results.
