# Read-only pointer inputs

Explicit pointer-input contracts let ordinary source values call C/C++ functions
whose parameters are read-only integer pointers. The wrapper owns a value
snapshot and borrows its address only through the native call and any immediate
result copy. No source pointer syntax, allocation or user release is required.

| Parameter mode | Source value | Exact native parameter |
| --- | --- | --- |
| `value-const-pointer` | Integer `T` | `const T*`, always nonnull |
| `optional-value-const-pointer` | `{present: boolean; value: T}` | `const T*`, null when `present` is false |
| `array-const-pointer` | `T[N]` | `const T*`, null when `N` is zero |
| `optional-array-const-pointer` | `{present: boolean; value: T[N]}` | `const T*`, null only when absent |
| `optional-array-const-buffer` | `{present: boolean; value: T[N]}` | `const T*`, then `std::size_t` element count |

`T` is a signed/unsigned 8/16/32/64-bit integer. Arrays are flat, with 0 through
4096 elements. The optional record must have exactly the two fields shown.
Its flag and record layout never cross the native ABI: only the selected
payload address or null does.

Optional arrays allow 0 through 4095 elements because the presence flag shares
the existing 4096-unit source aggregate budget. A present empty optional array
passes a pointer to one initialized wrapper-local sentinel element, so native
code can distinguish it from an absent array without dereferencing that element.
An absent array passes null. The counted mode passes zero for an absent array,
`N` for a present one, and zero for a present empty array. It does not pass the
presence flag as another native argument.

The first four modes each produce **one native argument**. The counted mode
produces a pointer and adjacent count, like
[`const-buffer`](cpp-foreign-const-buffer.md). `array-const-pointer` remains
uncounted and always passes null for an empty array. The binding author must
verify that a native function reads only the declared extent; a pointer type
alone cannot establish this. No mode adds a terminator or padding element to
the source array.

## Example

For a native declaration `int32_t sample_read(const int32_t* value);` which
accepts null to select its own default:

```json
{
  "name": "Read",
  "parameters": [{
    "name": "input",
    "type": "record:[{\"name\":\"present\",\"type\":\"bool\"},{\"name\":\"value\",\"type\":\"i32\"}]"
  }],
  "result": "i32",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_read",
    "languageLinkage": "c",
    "effects": "stateful",
    "noThrow": true,
    "parameterPassing": ["optional-value-const-pointer"],
    "noEscape": true,
    "safety": "trusted",
    "trustReason": "Accepts null or reads one initialized integer without modifying or retaining input storage."
  }
}
```

```ts
import cpp { Read } from "sample";
function result(): int64 {
  const explicit = Read({present: true, value: int32(12)});
  const nativeDefault = Read({present: false, value: int32(0)});
  return int64(explicit) + int64(nativeDefault);
}
```

The wrapper does not choose the native default or infer success/error codes.
A present zero passes a nonnull pointer to zero. An absent record still
evaluates its payload expression normally, once, before passing null. This is
not short-circuit source evaluation.

For a catalog binding named `Counted` using `optional-array-const-buffer`
with a `[0]uint8` payload, source code can pass both states explicitly:

```ts
const empty: [0]uint8 = [];
const absent = Counted({present: false, value: empty});
const presentEmpty = Counted({present: true, value: empty});
```

Both calls supply a native element count of zero. `absent` sends a null
pointer; `presentEmpty` sends a nonnull pointer to the call-scoped sentinel.
The native library decides what values the calls return.

## Composition and safety

- `noEscape: true`, `noThrow: true` and an explicit trusted reason are mandatory.
  Native code may not modify, free or retain borrowed input storage. For optional
  or empty inputs, it must handle null without dereferencing it.
- [Immediate pointer-result copies](cpp-foreign-optional-pointer.md) can copy
  a pointer into the wrapper's own input snapshot before that snapshot expires.
  `resultLifetime: "until-copy"` remains required. Returning a dangling pointer
  from a native function's own local storage is not permitted.
- [Output parameters](cpp-foreign-out-results.md) use separate initialized
  storage. [`nativeArgumentOrder`](cpp-foreign-argument-order.md) can place
  those outputs before or between inputs without changing source evaluation
  order. Counted optional arrays occupy two positions in that permutation;
  their pointer and count can be reordered like other expanded inputs.
- Exact C/C++ native type selection rejects mutable pointers, incompatible
  integer widths/signedness, `void*`, extra pointer levels or count parameters.
  C++ also requires `noexcept`; C retains the trusted nonthrowing contract.
- Read-only snapshots do not preserve native pointer identity or aliases between
  distinct source arguments. APIs requiring identity, writes or retained borrows
  need other contracts and are not silently adapted by these modes.

The present-empty sentinel is valid only through the call and immediate result
copy. Native code must not dereference it as an array element when the extent is
zero, nor retain its address. The counted mode makes the zero extent explicit;
for uncounted APIs, the library's contract must establish it independently.

The wrapper introduces no mandatory heap allocation. Scalar/optional inputs
have bounded value-copy cost; array snapshots may cost work proportional to
their extent, subject to ordinary C++ optimization. This is not a zero-copy or
measured performance claim. Runtime pointer length/provenance and external
contract correctness are not automatically verified by Koichiro through these
bindings. See [executed verification](koichiro-compiler-verification.md).
