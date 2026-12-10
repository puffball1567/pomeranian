# Compile-time array and record constants

Typed module constants support fixed arrays and structural records containing
fixed-width integers, booleans, byte strings and nested combinations of these
values. They use ordinary source types, not a separate compile-time type system.

```ts
type Entry = { label: string; samples: [3]int64 };
const DEFAULT: Entry = { label: "sensor", samples: [3, -7, 9] };
const TABLE: [2]Entry = [DEFAULT, { ...DEFAULT, label: "backup" }];
const COUNT: int64 = len(TABLE);
const LOW: int64 = toSorted(DEFAULT.samples)[0];
type RuntimeBuffer = [COUNT]uint8;

function read(index: int64): Entry { return TABLE[index]; }
function configure(value: Entry = DEFAULT): Entry {
  value.samples[0] = 42;
  return value;
}
```

References may precede their declarations. Type checking and dependency ordering
visit unused declarations and both sides of lazy expressions. Values are folded
before KIR emission; these declarations do not create runtime global variables,
initializers or shared mutable storage. Each ordinary use has value-copy
semantics. Modifying a local copy or a function result cannot modify the constant.
Owning string leaves retain the hosted string memory policy.

## Supported operations

- Array/record literals, field shorthand and spread, including nested values.
- Array length, checked indexing and record field selection.
- Structural equality/inequality, independent of record field spelling order.
- `concat`, `repeat`, constant-bound `slice`, `flat`, `toReversed`, `withElement`
  and comparator-free `toSorted`.
- `includes`, `indexOf` and `lastIndexOf` with comparable scalar or aggregate
  elements; missing matches return `false` or `-1`.
- Existing scalar/string constant expressions inside aggregate leaves, and
  aggregate operations inside scalar constant expressions.
- Conditional selection and boolean short-circuit evaluation.
- [Checked arithmetic and integer-parsing result records](cpp-result-constants.md),
  including their overflow/success flags and fixed-width values.
- [String/byte-array and explicit-endian integer conversions](cpp-byte-constants.md).

Record spread uses the last occurrence of a field. Array sorting follows the
existing signed/unsigned integer, boolean or unsigned-byte string ordering.
Invalid evaluated operations produce compilation errors rather than runtime
traps. Existing type-checking rules still reject invalid literal indices or
builder bounds even in unselected branches; a well-typed computed out-of-range
index in an unselected branch is not evaluated.

## Type resolution and limits

Constants may use transparent aggregate aliases, including forward aliases.
Array extents inside a module constant's declared type may be numeric literals
or named integer constants, including through aliases. For example,
`const N: int64 = 3; const A: [N]int64 = [1, 2, 3];` is supported. The
[joint type/value resolver](cpp-module-resolution.md) handles alternating
dependencies and rejects cycles. Derived integers such as `COUNT` can also
supply ordinary function/local type extents.

The ordinary type-shape limits remain in force (4096 storage units, fixed-array
rank eight, and the existing nesting/field limits). Each evaluated aggregate
also has an expansion limit of **65536 value nodes** including the root and
**65536 total string bytes** summed across all copied leaves. Builders check
their budgets before appending each copied value. Limits apply to intermediates
even if a subsequent projection or slice would discard most of the result.
They are compiler-resource guards, not whole-compilation memory bounds or
runtime allocation/stack/WCET guarantees.

Callable leaves, user-defined compile-time functions, callback array algorithms,
custom sort comparators and native public constant variables remain unsupported.
[Source exports and named imports](cpp-module-constants.md) preserve the same
folding and independent value semantics. Target layout evaluation is not enabled
by these operations.
Array builder bounds and `flat` depth accept integer module constants
and pure [constant expressions](cpp-constant-bounds.md), not runtime values or
compile-time user-function calls.

## Verification

Tests compare folded constants, runtime equivalents and independent handwritten
Go results, including integer-width extrema, byte strings, nested aggregates,
empty shapes, copy independence and lazy branches. Additional groups cover
defaults, captures, iteration/destructuring, native C++ record APIs and
freestanding object dependencies. Compiler memory tests cover success and
failure cleanup; limit tests cover aggregate growth and dependency chains.
Executed configurations/results are recorded in
[compiler verification](koichiro-compiler-verification.md).

[Floating module constants](cpp-floating-constants.md) compose with these fixed
aggregates; equality and searches use IEEE value comparisons for floating leaves.
