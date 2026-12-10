# Native argument placement

An optional `nativeArgumentOrder` contract adapts C/C++ declarations whose
parameters do not follow the default input-then-output layout. It supports
output-first APIs, interleaved inputs and outputs, and count-before-pointer
conventions. Source calls still take ordinary values in their declared order.
No user allocation or release is introduced.

## Contract

First construct the canonical native argument list:

1. Expand each explicit source parameter in source order. `const-buffer` and
   `string-buffer` contribute pointer, then element/byte count; other supported
   parameter modes contribute one argument.
2. Append synthesized outputs according to `resultPassing`. A scalar output
   contributes one pointer; a buffer contributes pointer, then capacity. Field
   outputs follow `outputFields`, using each `outputPassing` mode.
3. If `nativeArgumentOrder` is present and nonempty, use its zero-based indices
   to place those expanded arguments in the native call.

The list must be a complete permutation: each expanded argument occurs exactly
once. Missing, extra, duplicate, negative and out-of-range entries are rejected.
Omission or an empty list preserves the default layout. This is a mapping of
expanded native arguments, **not source parameter indices**. Pointer/count pairs
may be separated. Native return values do not occupy argument positions.

## Example

Suppose a binding accepts `input: [3]uint8, bias: uint8` and returns
`{status: int32; value: {data: [3]uint8; written: uint32}}`.
With these contract fields:

```json
{
  "parameterPassing": ["const-buffer", "value"],
  "resultPassing": "out-fields-status",
  "outputFields": ["data", "written"],
  "outputPassing": ["buffer", "pointer"],
  "nativeArgumentOrder": [5, 1, 0, 2, 4, 3],
  "noThrow": true,
  "noEscape": true
}
```

the placement is:

| Canonical index | Argument | Native position (zero-based) |
| --- | --- | --- |
| 0 | input pointer | 2 |
| 1 | input count | 1 |
| 2 | bias | 3 |
| 3 | data output pointer | 5 |
| 4 | data output capacity | 4 |
| 5 | written output pointer | 0 |

It matches a C declaration such as:

```c
int32_t read_samples(uint32_t* written, size_t input_count,
                     const uint8_t* input, uint8_t bias,
                     size_t capacity, uint8_t* data);
```

The catalog still supplies the header, symbol, source types, effects and reviewed
trusted safety metadata described in [binding catalogs](cpp-binding-catalog.md).
The source call remains `ReadSamples(input, uint8(13))`. C++ reference outputs
and concrete function-template specializations can use the same placement rule.

## Evaluation and safety

Source argument expressions are evaluated in source order, once each, before
the wrapper's native call. Placement changes only where their saved values and
wrapper-owned output addresses are passed. It does not delegate source-side
evaluation ordering to C++ function-argument evaluation rules.

Both argument expressions and exact native parameter types are permuted together.
Existing checks for pointer constness, references, integer widths, `size_t`, return
types and C++ `noexcept` remain in effect. Output initialization, capacities,
noescape requirements, lifetime rules and trusted-contract boundaries do not
change. This does not import a native struct layout or make an unsafe external
implementation safe automatically.

Type checking cannot detect a semantically incorrect permutation of arguments
with identical native types. Binding authors must review each native parameter's
meaning, including which capacity belongs to which buffer. Reordering cannot
inject constants, omit or duplicate arguments, introduce casts, or embed raw C++
expressions. There is no runtime permutation table or sorting; the emitted call
has its argument order fixed at compile time.

Automatic header discovery, dynamic output sizing, arbitrary native classes and
general ownership/exception interoperability remain separate work. See
[recorded verification](koichiro-compiler-verification.md) for tested layouts and
dynamic memory checks.
