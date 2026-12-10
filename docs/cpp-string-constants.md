# Compile-time byte-string constants

Typed module constants accept `string` and transparent string aliases in
addition to fixed-width integers and booleans. Constant dependencies may refer
forward to later declarations. Initializers are type checked, evaluated and
substituted into uses before KIR emission.

```ts
type Text = string;
const MESSAGE: Text = `${PREFIX}: ready`;
const PREFIX: Text = "device";
const SIZE: int64 = len(MESSAGE);
const FIRST: uint8 = MESSAGE[0];
type Buffer = [SIZE]uint8;

function describe(value: Text = MESSAGE): Text {
  return value;
}
```

The supported constant expression surface includes:

- String literals, concatenation, equality and ordered byte comparisons.
- Conditional selection and short-circuit boolean expressions.
- Template interpolation of constant strings, integers and booleans, including
  nested templates and all eight fixed integer widths.
- `len`, checked byte indexing and `slice(text, begin, end)`.
- `includes`, `indexOf`, `lastIndexOf`, `startsWith` and `endsWith`, including
  optional exact `int64` byte positions with runtime-equivalent clamping.
- Literal `replace` and `replaceAll`, with the existing byte-boundary semantics
  for an empty search string. Replacements do not scan newly inserted bytes or
  interpret special replacement-pattern syntax.
- `formatInteger` with radices 2 through 36, defaulting to decimal.
- Exact [byte-array conversions](cpp-byte-constants.md) through
  `stringFromBytes` and `stringToBytes<N>`.
- `parseInteger<T>` with a typed `{ok, value}` result; see
  [checked result records](cpp-result-constants.md). Invalid text or integer
  overflow returns `ok: false` and zero; an evaluated invalid radix is an error.

These operations use the same semantics as their runtime counterparts. Strings
are byte sequences, not sequences of Unicode code points. Embedded NUL,
non-UTF-8 bytes and non-ASCII text are preserved. Indices and search results are
byte offsets. Without a supplied position, search for an empty string starts
at zero, or at byte length for `lastIndexOf`. A supplied string position clamps
to `[0, len(text)]`; an empty needle is found exactly there. Negative string
positions are not end-relative. `endsWith` uses the position as an exclusive
end offset, whereas `lastIndexOf` bounds the match's starting offset.
See [string position semantics](cpp-strings.md#literal-search-and-replacement).
Integer formatting uses lowercase digits and handles signed
minima without signed negation overflow.

## Evaluation and limits

Every branch is type checked and its declared dependencies are resolved.
Only the selected conditional branch or required boolean operand is evaluated.
For example, `false ? slice("x", 3, 0) : "ok"` is valid, but unknown names,
cycles and invalid types in an unevaluated branch remain errors.

An evaluated string is limited to **65536 bytes**, including intermediate
concatenation or replacement results. A larger intermediate is rejected even
if a later slice would shorten it. Replacement growth is checked before
appending bytes. The limit is a compiler-resource guard, not a runtime allocator
budget or a total compilation memory/work bound.

Evaluated out-of-range indices, reversed or out-of-range slices, invalid radices
and other failing constant operations produce compilation errors with no KIR
output. User-defined function calls are not compile-time functions. A source
function shadowing a builtin does not become eligible for constant evaluation.
[Comparable array and record constants](cpp-aggregate-constants.md) may contain
strings. Callable constants remain outside this module-constant surface.

## Runtime and target behavior

Constants do not introduce runtime global variables, writable static storage or
global initialization functions. A string used at runtime becomes an owning
literal value under the existing hosted string policy; using the same constant
repeatedly is not a promise of shared storage or zero allocations.

If only a folded numeric or boolean result survives into executable code, the
original string does not require a hosted string runtime. Such constants can
provide freestanding array extents and scalar static assertions. A live string
variable still requires hosted memory and is rejected by the freestanding
profile. String constants can also supply defaults, local captures and native
C++ library function results; exporting constants themselves is not supported.

## Verification

The expression matrix compares folded values and runtime-equivalent operations
against independent Go results. Composition tests cover forward dependencies,
string aliases, defaults, shadowing, copies and captures. Separate native clients
and freestanding object audits check the two output profiles. Limit tests cover
65536-byte results, rejected growth, invalid operations, cycles and long
dependency chains. Compiler-memory checks include both successful generation
and rejection cleanup.

Executed configurations and results are recorded in
[compiler verification](koichiro-compiler-verification.md).
