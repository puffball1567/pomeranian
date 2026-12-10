# Labeled loop control

A loop can declare a label. `break label;` exits that enclosing loop;
`continue label;` advances it to its next iteration.

```ts
function find(rows: [3][3]int64, wanted: int64): int64 {
  let found = -1;
  scan: for (const [index, row] of rows.entries()) {
    for (const value of row) {
      if (value == wanted) {
        found = index;
        break scan;
      }
    }
  }
  return found;
}
```

Labels work on `while`, `do … while`, classic `for` and fixed-array/byte-string
`for … of`, including `entries()` and destructuring bindings. A labeled jump may
cross intervening loops, lexical blocks and switches. Unlabeled jumps retain
their existing nearest-loop/switch behavior.

`continue` on a classic `for` performs its update list before the next condition
check. On `do … while` it checks the condition; on `for … of` it advances the
existing snapshot cursor. `break` skips the update and next condition check.
Neither jump re-evaluates an iterable snapshot or duplicates an operand.

## Scope and diagnostics

Labels have a separate namespace from local values. Their scope is the labeled
loop, not the rest of the function. Active enclosing loops cannot share a label,
but disjoint loops and different functions may reuse one. Local arrows cannot
jump to a label in their creator's body.

Unknown/out-of-scope targets, duplicate active labels and statements following
an unconditional jump are rejected. A label must annotate a loop directly;
block/switch labels, stacked labels and arbitrary `goto` are not supported.
Existing conservative return analysis still requires a result after a loop in
a value-returning function, even if a particular loop condition is constant.

## Lowering, cleanup and cost

The frontend lowers labels into existing typed KIR blocks, scalar state,
conditionals and ordinary loop/switch jumps. No new unstructured KIR operation
is introduced. A jump to the nearest eligible target becomes an ordinary
`break` or `continue`, with no routing state.

Cross-loop jumps use one private `int64` signal per function activation. They
leave intervening loops/switches through ordinary `break`, with signal tests at
those exits. The target consumes and clears the signal before continuing or
breaking. Nested calls and recursion do not share that state. Natural exits
can also execute these signal tests; zero overhead is not promised.

These are normal lexical scope exits: owning strings and value aggregates are
automatically destroyed. No jump enters a scope, bypasses initialization or
requires user-managed release. General resource-owner/borrow backedge analysis
is not made available by this syntax.

Label routing itself needs no heap or hosted runtime. Scalar labeled loops
compose with freestanding output and the existing source-loop iteration budget.
Routing does not count as an additional source iteration and does not establish
a worst-case execution-time guarantee. A function is limited to 256 loop labels
and 4,096 generated routing checks; ordinary parser nesting limits still apply.

## Verification

Tests compare handwritten Go with generated C++ for loop updates, nested
switch exits, multiple active targets, while/do conditions, snapshot ranges and
scoping. A native call-count fixture checks condition/update calls, while
heap-backed string temporaries and aggregates exercise cleanup on crossed scopes.
Freestanding and hosted programs run under sanitizers and Valgrind; compiler
memory tests cover normal generation and label diagnostics. Executed results
are recorded in [compiler verification](koichiro-compiler-verification.md).
