# Fixed-array value search

The C++ source frontend overloads `includes`, `indexOf` and `lastIndexOf` for
fixed arrays. String arguments retain their existing substring semantics.

For predicate-based element copies, including non-comparable callable elements,
see [checked value searches and explicit fallbacks](cpp-array-algorithms.md#checked-value-searches-and-explicit-fallbacks).

```ts
function result(): int64 {
  const items = [{name: "first", id: 7}, {name: "second", id: 9},
                 {name: "first", id: 7}];
  const needle = {name: "first", id: 7};
  assert(includes(items, needle));
  assert(indexOf(items, needle) == 0);
  return lastIndexOf(items, needle); // 2
}
```

| Operation | Result |
| --- | --- |
| `includes(array, value)` | Boolean indicating any equal element |
| `indexOf(array, value)` | First equal element's int64 index, or -1 |
| `lastIndexOf(array, value)` | Last equal element's int64 index, or -1 |

Equality is by value for matching fixed integers, booleans, owning byte strings,
nested arrays and records composed of these types. Strings compare exact bytes,
including NUL. Records and arrays use structural value equality, not JavaScript
object identity. Function-bearing values and general resources are not
comparable. The needle must match the element type; literals are contextually
checked, so `indexOf(aUint8Array, 256)` is rejected rather than truncated.

Both operands are evaluated exactly once, left to right, into independent value
snapshots before searching. The needle is evaluated even for an empty array.
An optional third argument is an exact `int64` search start:

```ts
const values = [7, 2, 7, 4];
indexOf(values, 7, 1);      // 2
lastIndexOf(values, 7, 1);  // 0
includes(values, 7, -2);    // true: starts at index 2
```

Forward search starts at the given position, inclusive. Negative positions are
relative to the end; a position below `-N` clamps to zero and a position at or
above `N` searches nothing. Reverse search starts inclusively at the position:
a position at or above `N` clamps to `N - 1`, while a position below `-N`
searches nothing. Omitted starts are zero for forward search and `N - 1` for
reverse search. All signed 64-bit starts, including both extremes, are valid;
normalization does not negate the start or overflow. No start is dereferenced
before range normalization. Other integer widths require an explicit conversion.

The array, needle and supplied start are evaluated once, in that order, before
checking the search range. Even an empty array or an out-of-range start evaluates
every supplied argument. Module constants use the same range semantics.
[String searches](cpp-strings.md#literal-search-and-replacement) also support
positions, but clamp negative positions to zero instead of counting from the end.

Empty arrays return false/-1; search loops do not access an element or underflow
their reverse cursor. Search stops at the first match in its traversal direction.
The input is not mutated. User-defined functions and local callable bindings
retain the normal name-shadowing rules.

The implementation uses bounded loops, no callback dispatch and no additional
dynamic search container. Search performs at most N equality checks; equality
of nested values has its own cost. Snapshot copying is additional work and may
allocate for string-bearing values, which require the hosted memory policy.
No constant-time or allocation-free guarantee is made for those values.

Implementation is split between frontend array checking and dedicated KIR
validation/emission in `kir/array_value_search.go`. Regression tests cover the
three operations, empty and duplicate values, nested/record/string equality,
type rejection and operand evaluation. Executed memory-test results are recorded
in [compiler verification](koichiro-compiler-verification.md).
