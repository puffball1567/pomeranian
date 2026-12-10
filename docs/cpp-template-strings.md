# Typed template strings

The C++ source frontend supports backtick-delimited string expressions with
`${expression}` interpolation:

```ts
function describe(size: uint64, ready: boolean): string {
  return `size=${size}, ready=${ready}`;
}
```

The result is an ordinary owning byte string. Interpolation accepts strings,
fixed-width integers and booleans. Integers use decimal formatting at their
declared signedness and width; booleans produce `true` or `false`. There is no
JavaScript-style dynamic conversion of arrays, records, functions, null or void
values. Select an aggregate's scalar/string field explicitly when formatting it.

## Expressions and evaluation

Interpolations support the existing typed expression grammar, including calls,
field/index access, conditionals, immediate arrows and nested templates. For
example:

```ts
function label(value: int64, enabled: boolean): string {
  const state = enabled ? "on" : "off";
  return `[${`value=${value}`} state=${state}]`;
}
```

Expressions are evaluated once, from left to right. Conditional expressions
inside a substitution retain their ordinary lazy evaluation. A quoted brace,
a comment containing braces, or an object/arrow body inside a substitution does
not terminate it. Tagged templates and raw-template objects are not supported.

Templates compose with ordinary string locals, arrays/records, parameters,
return values, default arguments and scope-bound immutable captures. Existing
scope and initialization checks still apply. Module string constants remain
unsupported. Native [owning string APIs](cpp-library-strings.md) can return
templates; C ABI exports cannot expose string signatures.

## Text and escapes

Literal text can span lines. Source newline bytes and UTF-8 bytes are preserved;
this is byte-string behavior, not JavaScript newline normalization or Unicode
character indexing. The ordinary escapes `\n`, `\r`, `\t`, `\0`, `\xHH`,
`\\`, `\"` and `\'` remain available. Within templates, a backslash before
a backtick quotes it, and `\${` writes a literal interpolation opener. These extra escapes
are not added to ordinary single/double-quoted strings. Unicode escapes and
backslash-newline continuation remain unsupported.

Empty substitutions, malformed escapes and unterminated templates are errors.
Lexical template nesting is limited to 32. Each text fragment retains the
65,536-byte decoded literal limit, and fragments count toward the frontend's
existing 128-node expression budget.

## Lowering and memory

Templates lower to existing typed KIR string literals, integer formatting,
boolean selection and concatenation operations. Neither KIR nor the C++ backend
needs source-template parsing. Empty literal fragments are removed, and binary
concatenations form a balanced tree to avoid a linearly deep sequence of copied
prefixes.

Generated strings retain automatic hosted C++ ownership and cleanup. Formatting
and concatenation can allocate and copy; this is not an allocation-free or
fixed-capacity formatting API. The freestanding source profile rejects templates
just as it rejects other hosted strings. Target-specific allocation budgets and
hard real-time guarantees are not provided by this feature.

Tests compare complete output bytes with handwritten Go, including embedded NUL
and non-UTF-8 bytes. A checked native C++ fixture exposes call counts to verify
substitution order, exactly-once evaluation and lazy branches. Compiler and
generated-program memory checks are recorded in
[the verification report](koichiro-compiler-verification.md).
