# Checked call-scoped C-string arguments

An explicit binding may pass a source `string` to a native
`const char*` parameter with `parameterPassing: ["c-string"]`.
Hosted memory, `noThrow: true`, an explicit trusted reason and
`noEscape: true` remain required.

The generated wrapper owns a string snapshot. Before calling native code it
checks that the string contains no NUL byte, then passes `c_str()`. Empty
strings produce a valid pointer to a terminator, never a null pointer.
Non-UTF-8 bytes are preserved; no encoding conversion is performed.

Embedded NUL at any position, including the final source byte, triggers the
existing fail-stop trap before the native call. This is not truncation, an
exception or an optional result. Use the length-bearing `string-view` mode for
binary data with NUL bytes. Even a native function declared pure has an
observable wrapper trap, which participates in call-order analysis.

For example, a catalog entry for a nonthrowing native byte counter can use:

```json
{
  "name": "CountBytes",
  "parameters": [{"name": "text", "type": "string"}],
  "result": "u64",
  "contract": {
    "header": "text/api.hpp",
    "symbol": "text::count_bytes",
    "parameterPassing": ["c-string"],
    "noEscape": true,
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed read-only synchronous scan through the terminator."
  }
}
```

```ts
import cpp { CountBytes } from "text";
function result(): int64 {
  return int64(CountBytes("hello"));
}
```

The external function must not write to the storage, release it, read past its
terminator or retain the pointer beyond the call. This is an explicit trusted
contract, not a verified pointer-lifetime proof. The exact function-pointer
cast rejects `char*`, `const unsigned char*` and throwing signatures.
Nullable pointers, writable output buffers, returned pointers and arbitrary
pointer arithmetic are not exposed to source users.

The NUL scan is linear in byte length; wrapper value snapshots may also
copy/allocate. This mode is neither zero-copy nor a bounded-memory contract.
It enables C-string-shaped arguments in the existing native binding path; it
does not automatically discover C headers, wrap throwing APIs or add C ABI
exports. Native declaration/linkage compatibility is still required.

Tests cover empty, short and long strings, high bytes, exact signature
rejections, and fail-stop behavior for leading/interior/trailing NUL under
UBSan. Valid workloads use the existing handwritten Go comparison and
ASan/UBSan, LSan and Valgrind matrix.
