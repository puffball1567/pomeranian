# Checked floating-to-integer conversion

`tryInteger<T>(value)` converts a `float32` or `float64` into one of the eight
fixed-width integer types (`int8` through `int64`, `uint8` through `uint64`).
It returns an ordinary value record `{ok:boolean,value:T}`. No allocation,
reference count, manual release or new lifetime rule is involved.

```ts
function samples():void {
  const small = tryInteger<int8>(127.9);   // {ok:true, value:127}
  const negative = tryInteger<int8>(-128.9); // {ok:true, value:-128}
  const zero = tryInteger<uint8>(-0.9);    // {ok:true, value:0}
  const overflow = tryInteger<uint8>(256.0); // {ok:false, value:0}
}

function readIndex(value:float64):int64 {
  const index = tryInteger<int32>(value);
  return index.ok ? int64(index.value) : -1;
}
```

The operation truncates toward zero **before checking integer range**. NaN,
either infinity, or a truncated value outside the target range returns
`ok:false` and integer zero. Failure does not trap, throw or terminate the
process. The operand is evaluated exactly once, including on failure. Signed
zero and finite subnormals convert successfully to zero.

Range checks use the actual floating value, not the decimal text or an integer
that existed before an earlier lossy conversion. For example, converting
`UINT64_MAX` to `float64` rounds to `2^64`; `tryInteger<uint64>` correctly
rejects that rounded value. Use checked integer parsing for exact integer text
rather than routing it through floating point.

This is a checked conversion, not `bitCast`, saturating arithmetic, a
JavaScript coercion, or the behavior of an unchecked C++ cast. An integer,
boolean, string or aggregate argument is rejected. A noninteger target is
rejected. Existing implicit conversion rules are unchanged; `int64(value)`
with a floating argument remains a diagnostic. Type aliases of concrete
integer targets are accepted. Generic target parameters are not enabled.

## Lowering and boundaries

KIR uses `float-to-integer`, one floating argument, and the result record's
integer field to identify the target. Validation rejects unrelated expression
metadata and malformed result records. The generated helper checks finite
input, computes `std::trunc`, then compares against exactly representable
exclusive power-of-two bounds **before** the integer cast. In particular,
it does not round `INT64_MAX` or `UINT64_MAX` to a floating maximum: doing so
could admit an out-of-range cast. The helper is a typed, nonallocating C++
template and has no data-dependent loop.

The existing IEEE binary32/binary64 profile and rejection of fast/finite-only
math remain in effect. The host must keep the default nontrapping FP
environment. Cross-target FP environments and floating freestanding support
are not added. Native C++ record exports can publish both result fields;
the current scalar C ABI can publish wrapper functions for the flag and value,
not the result record itself.

## Verification

`TestCPPFrontendFloatingIntegerDifferential` compares all 16 source/target
combinations against handwritten Go using exact `math/big.Rat` and
`math/big.Int` truncation and range tests. It never uses an out-of-range Go
machine conversion as the oracle. Fixtures combine seeded random IEEE bit
patterns, signed zeros, subnormals, quiet/signaling NaNs, infinities, and
neighboring representable values around every target's range endpoints.
Aliases, callbacks, fixed-array algorithms, destructuring and once-only Box
effects are included. Separate module and C++/C ABI client tests cover integration.

Koichiro gates compiler and generated programs before compilation. Native checks
include UBSan with `float-cast-overflow`, ASan and full Valgrind. Compiler-memory
tests exercise accepted and rejected source shapes without intentionally
crashing executables. Environment-dependent LSan execution is controlled
separately. Executed results and limitations are recorded in
[the verification log](koichiro-compiler-verification.md).
