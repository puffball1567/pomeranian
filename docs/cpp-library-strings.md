# Owning strings in native C++ library APIs

Ordinary exports accept and return `string` and fixed arrays whose leaf type is
`string`, including nested and zero-length arrays. Transparent aliases and
exported top-level arrows use the same rules.

```ts
export function greet(name: string): string {
  return `Hello, ${name}!`;
}

export function decorate(names: [2]string): [2]string {
  return map(names, (name: string): string => greet(name));
}
```

Generate an implementation and header with the existing
[library driver modes](cpp-source-driver.md). For namespace `sample`, the header
contains ordinary C++20 declarations:

```cpp
std::string greet(std::string p0) noexcept;
std::array<std::string, 2> decorate(std::array<std::string, 2> p0) noexcept;
```

The generated header includes its own standard type dependencies. A consumer
can include it first, compile separately, and link the generated implementation:

```cpp
#include "library.hpp"

int main() {
  std::string original = "world";
  auto message = sample::greet(original);
  auto names = sample::decorate({"Ada", "Lin"});
  return original == "world" && message == "Hello, world!"
      && names[0] == "Hello, Ada!" ? 0 : 1;
}
```

## Ownership and cost

Parameters and results are owning values. Passing an lvalue copies it; updating
the parameter cannot change the caller's original. Results outlive the callee,
and copying an array independently copies its string elements. Embedded NUL and
non-UTF-8 bytes are preserved; this is not a null-terminated C string interface.

The public wrapper moves its already-owned string or string-array parameters
into the implementation, avoiding a second boundary copy. This does not remove
all copies inside function bodies or promise allocation-free execution. C++
callers may explicitly move values they no longer need; the source language
does not require manual release or ownership annotations for this API.

These signatures require hosted memory even in unused functions or zero-length
string arrays. They do not implement the planned bounded allocator policy or
freestanding strings. Allocation failure within a generated `noexcept` function
is fail-stop. A C++ lvalue argument copy happens before entering that function
and can throw in the caller; this is not a recoverable source exception API.

## Boundary restrictions

Consumer and implementation must use compatible C++ ABIs, standard libraries,
runtime allocation environments and build settings. No cross-toolchain binary
compatibility is promised. Dynamic-library packaging is not added here.

`export c` still rejects strings and all array signatures. Selected scalar C
exports can coexist, and only those exports appear in the C header. Public
raw pointers and general resource owners remain unsupported. Public
[records](cpp-library-records.md) can contain owning strings and string arrays.
Concrete [native callbacks](cpp-library-callbacks.md) can carry these public
string values through typed `noexcept` signatures.
Source defaults are not emitted as C++ default arguments. This does not enable
the retained Go emitter's hosted string path.

## Verification

`TestCPPFrontendLibraryStringsDifferential` compiles the implementation and its
C++ consumer as separate objects, then compares every observed byte with an
independently written Go oracle. It covers lvalues, moved values, temporaries,
empty/heap-backed strings, nested arrays, independent copies, source defaults,
void consumers, aliases, arrows and coexistence with a scalar C API.

The test runs at O0/O2 with UBSan, ASan/UBSan, standalone LSan and Valgrind.
Negative tests retain the ABI boundary, and compiler memory tests cover both
successful library generation and rejection cleanup. See the executed
[verification results](koichiro-compiler-verification.md).
