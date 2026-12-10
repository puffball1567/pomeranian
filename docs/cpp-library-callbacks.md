# Native C++ library callbacks

Native library exports accept and return concrete function values, including
fixed arrays of callbacks and higher-order signatures. Every nested parameter
and result must itself be a public scalar, owning string, fixed array or
callback; `void` is allowed only as a function result. Records and general
resource owners remain unsupported within callback signatures. Public
[records](cpp-library-records.md) may themselves contain ordinary callbacks.

```ts
type Callback = (x: int64) => int64;

function Increment(x: int64): int64 { return x + 1; }

export function Apply(x: int64, callback: Callback): int64 {
  return callback(x);
}

export function GetCallback(): Callback { return Increment; }
```

For a library namespace named `sample`, a separately compiled C++20 client can
use the generated public header directly:

```cpp
#include "library.hpp"

static std::int64_t identity(std::int64_t value) noexcept { return value; }

void example() {
  auto first = sample::Apply(41, identity);  // 41
  auto callback = sample::GetCallback();
  auto second = callback(41);              // 42
}
```

The generated callback type is a native `noexcept` function pointer, expressed
as `std::add_pointer_t<Result(Parameters...) noexcept>`. Headers include their
own standard type dependencies, including strings appearing only inside nested
callback signatures. There is no `std::function`, closure allocation or erased
dispatch wrapper. Ordinary value-copy semantics still apply to callback
arguments; owning strings and arrays can incur copies and allocations. This
is not a zero-copy or measured performance claim.

## Contracts and limits

- A potentially throwing function, mismatched signature or capturing C++ lambda
  is not implicitly convertible to the public callback type. Capture-free
  `noexcept` lambdas are usable when convertible to the exact function pointer.
- Returned source function pointers refer to functions, not a producing stack
  frame. They remain usable while the containing library code remains loaded.
  Source closures with captured state are not exported through this facility.
- Null callbacks may be returned, stored and forwarded. Source invocation checks
  for null and traps before an invalid call. Native C++ clients must check null
  before invoking a returned pointer themselves.
- String parameters and results own their bytes, including embedded NUL. The
  same compatible C++ ABI and standard library requirements as the existing
  native string API apply. This is not a C ABI adapter or a plugin unload policy.
- `export c` remains scalar-only. C callback conventions, context pointers,
  borrowed reference parameters, exceptions and arbitrary member functions are
  not introduced by this feature.
- Native callback bodies are external code. The signature and null checks do
  not prove their implementation safe, thread-safe, terminating or free of
  dangling state. Existing Koichiro checks on the compiler are not certification
  of arbitrary client callbacks. Exceptions escaping a `noexcept` callback
  terminate; allocation before entry can still throw in caller-side code.

## Verification

`TestCPPFrontendLibraryCallbacksDifferential` compiles the generated library and
client as separate objects. It compares 203 inputs, including signed 64-bit
extrema, to handwritten Go in five modes: O0/UBSan, O2/UBSan, ASan/UBSan,
standalone LSan and Valgrind. Each input checks 17 scalar observations, seven
complete byte strings and an empty-array size. Coverage includes native and
returned callbacks, nullable forwarding, callback arrays, higher-order calls,
void sinks, source arrows, string arrays and copy independence.

Additional tests reject nested private types, C ABI callbacks and captured
source closures; reject incompatible native function types; and verify null
invocation traps at O0 and O2. Compiler-memory checks cover both valid and
rejected sources. Run results are recorded in
[compiler verification](koichiro-compiler-verification.md).
