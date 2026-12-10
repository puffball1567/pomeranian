# Fixed-array sorting with a comparison function

`toSorted(values, compare)` returns a sorted copy without modifying `values`.
The comparator receives two element values and returns a signed fixed-width
integer: negative means left first, zero means equivalent, positive means right
first. Equal elements retain their original order for a consistent comparator.

```ts
type Row = { score: int64, name: string };
const rows: Row[3] = [
  { score: 2, name: "first" },
  { score: 1, name: "second" },
  { score: 2, name: "third" }
];
const ordered = toSorted(rows, (a: Row, b: Row): int64 =>
  a.score == b.score ? 0 : a.score < b.score ? -1 : 1
);
// Names: second, first, third. rows is unchanged.
```

Prefer comparisons over `a.score - b.score`: fixed-width subtraction wraps and
can give the wrong ordering near the integer bounds. All four signed result
widths are supported. Boolean, unsigned, aggregate and void comparator results
are rejected. There is no optional index parameter.

Elements can be any currently supported concrete fixed-array value: integers,
booleans, strings, records, nested arrays and function pointers. The result has
the same element type and length. Existing fixed-array limits apply, including
4,096 elements. An expected array type can provide context for narrow literals
or an empty array.

Named functions, typed callable values, inline arrows and scope-bound const
arrows are accepted. Synchronous initialized-const captures follow the existing
[array callback rules](cpp-array-algorithms.md). [Borrowed retained method environments](cpp-borrowed-sort.md) are also supported.
General mutable-variable and escaping captures are not added. The one-argument `toSorted(values)` and key-based
[`toSortedBy(values, key)`](cpp-array-sort.md) retain their existing behavior.

## Evaluation and bounded comparison schedule

Input, comparator and captured environment values are evaluated once, in that
order, before comparisons. The input becomes a value snapshot. Each invocation
receives element copies, so mutations to comparator parameters do not change
that snapshot or the source array.

Sorting merges adjacent runs of lengths 1, 2, 4 and so on. In each pass, run
pairs are visited left to right. While both runs contain values, the comparator
is called once with their current left and right heads. A nonpositive result
selects the left head; a positive result selects the right head. The remaining
run is then copied without further comparisons. This schedule is independent
of the C++ standard library's sorting implementation.

Empty and singleton arrays evaluate all arguments but do not call the
comparator. A typed null comparator traps only when a comparison is needed.
Errors during argument evaluation are not hidden by a short input or a
discarded result. A comparator trap stops sorting immediately.

An inconsistent/stateful comparator can produce a nonsensical order, but cannot
violate a native sort's ordering precondition: user comparators never enter
`std::sort`. Each comparison consumes an index. The operation remains a
permutation and makes at most `N * ceil(log2(N))` comparisons for `N >= 2`,
provided each callback returns. This bounds sorting work, not callback execution
time, allocation cost, recursion or target WCET.

## Memory and target scope

KIR uses `array-toSorted` with an input, a typed comparator and optional captured
values. Validation checks matching element parameters, a signed integer result,
the unchanged result shape and unrelated metadata.

The C++ emitter sorts fixed index buffers, keeping the value snapshot in its
original order throughout comparisons. Two index buffers use
`2 * N * sizeof(std::size_t)` bytes, in addition to input/result values and
callback parameters. There is no dynamic sorting container. Strings and value
copies can allocate, and callback parameter copying may dominate the cost for
large records. Key-based sorting is usually preferable when extracting a key
is expensive because it computes that key only once per element.

String-containing values retain hosted automatic ownership. No manual release
is required. This does not introduce allocator budgets or expand the audited
freestanding expression subset. The retained Go emitter rejects this operation;
handwritten Go supplies independent reference implementations for tests.

## Verification

Tests cover stable record ordering, extreme signed comparator results, all
signed return widths, string/array/function elements, independent copies,
const captures, null callbacks, traps, builtin shadowing and maximum capacity.
Native call counters and a value-based handwritten Go merge reference check
evaluation order and deliberately contradictory comparisons. See
[executed verification results](koichiro-compiler-verification.md).
