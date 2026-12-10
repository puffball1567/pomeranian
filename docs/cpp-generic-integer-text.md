# Integer text conversion in generic functions

Hosted integer formatting and parsing accept constrained value, target and
radix parameters. Their values remain the native fixed-width integer and
owning byte-string types.

| Operation | Constraints | Result |
| --- | --- | --- |
| `formatInteger(value)` | Concrete integer or integer-constrained value | Owning decimal string |
| `formatInteger(value, base)` | Integer-constrained value; independent integer-constrained or concrete integer base | Owning string in the selected base |
| `parseInteger<I>(text)` | Concrete integer or integer-constrained target | `{ok: boolean, value: I}`, using decimal |
| `parseInteger<I>(text, base)` | Integer-constrained target; independent integer-constrained or concrete integer base | Checked full-string conversion |

`integer`, `signedInteger` and `unsignedInteger` all supply the necessary
integer proof. Constraints are checked universally, including unused
functions. `number`, `floating`, `ordered`, `comparable` and unconstrained
parameters are insufficient for either a value/target or a radix. Formatting
has no builtin type arguments; parsing takes its one target through the
existing `parseInteger<I>` syntax.

```ts
function encode<I extends integer, B extends integer>(value: I, base: B): string {
  return formatInteger(value, base)
}

function decode<I extends integer, B extends integer>(text: string, base: B, fallback: I): I {
  const result = parseInteger<I>(text, base)
  return result.ok ? result.value : fallback
}

function result(): int64 {
  const hex: (value: uint8, base: uint16) => string = encode
  return int64(decode(hex(uint8(42), uint16(16)), uint64(16), uint8(0)))
}
```

## Text and range semantics

Bases retain the existing precondition **2 through 36**; an omitted base is
10. This increment does not introduce a checked invalid-base API or execute
invalid-base tests. Formatting uses lowercase ASCII digits, a minus sign for
negative signed values, and no prefix or grouping characters. Every source
width retains its own signedness, including signed minima and uint64 maximum.

Parsing consumes the complete string and checks the target's actual width.
A single leading plus is permitted for both signed and unsigned targets.
Unsigned targets reject a leading minus, including `-0`; signed targets accept
negative zero. Uppercase and lowercase digits are accepted when the base
permits them. There is no automatic base detection, prefix stripping,
whitespace trimming, underscore syntax or partial-string parsing. A sequence
such as `0x10` can be ordinary digits in a sufficiently high explicit base;
it is not interpreted as a hexadecimal prefix.

Empty strings, malformed signs, invalid digits, embedded NUL, invalid UTF-8
bytes, trailing data and overflow return `{ok:false,value:0}`. Failure does
not return a partially parsed value or an overflow boundary. These are normal
checked results; no intentional process trap is executed by the tests.

## Composition and ownership

Type defaults, concrete contextual function values, result-context inference
for those function values, direct constraint forwarding, source imports and
re-exports compose with formatting/parsing. Local parsed-result records may
contain the integer parameter; field access and conditional fallback can
return that parameter or a fixed array without adding generic record signatures.

The C++ operations snapshot the value or owning text before evaluating the
radix, then call the existing character-conversion helpers. This staging also
applies to effectful generic operands and discarded conversions. No generic
sibling-order wrapper, manual lifetime, unsafe ownership override or numeric
dispatch object is introduced. Other unresolved generic sibling-expression
limits remain in force.

Formatting returns an owning string, and parsing only borrows that staged
string during the conversion. The existing automatic value ownership policy
is unchanged. Integer-only modules do not acquire the IEEE floating profile.
These are hosted string operations; no freestanding string runtime or retained
Go-backend text lowering is introduced.

## Verification

`TestCPPFrontendGenericIntegerText` compares 64 boundary/random seeds across
all 35 bases, for 2,240 formatting groups. Eight value widths/types each expose
nine complete strings, ten integer observations and nine success flags,
covering all eight radix widths/types plus decimal defaults and callbacks.
A separate 3,036-group strict parsing matrix covers lexical failures, arbitrary
byte strings, all target boundaries and uppercase/plus variants at every base.
Handwritten Go uses `strconv` for independent digit/range conversion and an
explicit one-leading-plus rule for unsigned parsing.

Sixteen reached/unreached effect rows check operand trace 123456 and discarded
conversion trace 1234, including failed parsing. Twenty accepted/rejected
compiler inputs receive additional memory checks. The suite requests Clang
O0/O2 UBSan, GCC UBSan, ASan/UBSan, LSan subject to an independent runtime
control and full Valgrind. See [executed results](koichiro-compiler-verification.md).
