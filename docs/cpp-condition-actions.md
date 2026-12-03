# Actions before a conditional decision

`if`, `else if` and `switch` can execute actions before evaluating their condition
or subject. Separate actions from the decision expression with a semicolon:

```ts
function result(): int64 {
  let value = 0;
  let row = [2, 3];
  if (value = row[0], row[1] += value; value > 0) {
    return row[1];
  }
  return 0;
}
```

The action forms are the same as ordinary statement/for-action forms: assignment,
compound update, increment/decrement, supported function-call statements and
array/record destructuring reassignment. Comma-separated actions run left to
right exactly once, then the decision expression runs. Existing lazy logical
updates and optional calls retain their evaluation rules. Destructuring keeps
its snapshot semantics and local-name-only leaf targets.

An `else if` action list runs only when execution reaches that alternative.
Initializer actions still run when the condition is false or the switch has no
matching case. Writes affect the existing mutable binding and remain visible
after the conditional. Writes through `const`, unknown names, type/shape
mismatches and non-boolean `if` conditions are rejected as in ordinary code.

Existing `let`/`const` initializer declarations remain supported, with names
scoped to that conditional and its alternatives. Declaration and action forms
cannot be mixed in one initializer list. Empty action initializers, assignments
without a separating semicolon and arbitrary discarded arithmetic expressions
are not introduced. `while` does not gain an initializer clause.

Delimiter-aware detection distinguishes the separator from semicolons inside
arrow bodies. Lowering reuses ordinary checked statements in a lexical block;
there is no new runtime mechanism or allocation.
