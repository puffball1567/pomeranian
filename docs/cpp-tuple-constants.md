# Tuple constants and constant positions

Module constants can construct positional tuples and evaluate tuple length,
fixed-array conversion, spread/concatenation, slicing, reversal and replacement.
Results become ordinary canonical record/array values before KIR emission.

```typescript
const INPUT: [int64, boolean, int64] = [20, true, 22];
const REVERSED: [int64, boolean, int64] = INPUT.toReversed();
const COUNT: int64 = INPUT.length;
type Buffer = [len(INPUT.slice(0, 2))]int64;

function result(): int64 {
  let pair: [int64, int64] = [40, 2];
  pair[(COUNT - 1) / 2 - 1] = 40;
  const selected = pair.slice(1 - 1, COUNT - 1);
  const values: Buffer = selected.toArray();
  return values[0] + values[1];
}
```

Tuple read/write positions and `slice`/`withElement` bounds accept pure checked
constant expressions. Arithmetic, conversions, comparisons, conditional
selection, module aggregate/string reads and supported constant builtins use
the existing typed evaluator. Integer widths, wrapping and signed/unsigned
conversions retain their normal language semantics. Slice clamping and strict
replacement/index bounds remain unchanged.

Every branch must be pure before folding. Evaluation of a pure expression
remains lazy: a division in an unselected constant branch is not executed.
Runtime names and calls are rejected even in an unselected shape branch.
Ordinary local `const` bindings are runtime values in this environment and
are not propagated into type/position expressions.

The module-constant subset covers fixed integers, floating values, booleans, byte strings and
supported nested fixed aggregates. Complex values, Maps, dynamic
arrays, callbacks and resource-bearing values retain their existing constant
restrictions. Declared extension methods are not executed by constant folding,
even when their name matches a builtin tuple method. Array-size expressions
also reject such runtime method names in dormant branches; a method call is
never silently replaced with the builtin operation to obtain a type shape.

All tuple results share the existing aggregate budgets of 65,536 value nodes
and 65,536 copied string bytes. Selected values are referenced until the
budget is checked, then copied into independent constants. Intermediate
operations must fit the budget even if a later slice discards their data.
Dependency cycles and invalid types/positions produce ordinary compiler errors.

Tuple-derived integer constants can size fixed arrays and compose with local
type aliases. Freestanding scalar results retain explicit array/record budgets.
This facility does not execute arbitrary compile-time functions or change
runtime automatic memory management.

[Verification results](verification/tuple-constants.md)

[Floating constant evaluation](cpp-floating-constants.md) also preserves floating
leaves through tuple operations and uses IEEE equality for aggregate comparisons.
