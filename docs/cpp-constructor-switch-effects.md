# Switch effects during constructor initialization

Constructor initialization branches can use `switch` to update local variables
and already initialized fields before assigning the remaining required fields.
Switches also compose with local loops:

```ts
class Reading {
  value: int64;

  constructor(input: int64) {
    if (input > 0) {
      let total = 0;
      for (let index = 0; index < 3; index++) {
        switch (index) {
          case 0: total += input; break;
          case 1: total += 2; continue;
          default: total += 3;
        }
        total += 1;
      }
      this.value = total;
    } else {
      let total = 0;
      switch (input) {
        case 0: total = 42; break;
        default: total = 0;
      }
      this.value = total;
    }
  }
}

function result(): int64 {
  return new Reading(35).value;
}
```

The [public example](../examples/constructor-switch-effects/main.kirsrc) returns
`42`. A case `break` exits the switch; the following loop statement still runs.
A case `continue` continues the enclosing loop and skips that statement.

## Control and evaluation

An effect-only switch does not need a default or an exhaustive case set.
Existing switch typing, single subject evaluation, lazy left-to-right case
search and fallthrough behavior remain in force. Nested switches, conditional
breaks, for/while/do loops and existing labeled loop jumps keep their ordinary
meaning. A `continue` still needs an enclosing loop; a switch alone is not a
continuation target. Labels must resolve inside the same function/helper.

Case-local declarations and deferred calls require explicit braced blocks.
Deferred arguments retain their existing snapshots. Guards run at their
lexical scope exits, including case fallthrough and loop jumps; they do not
remain alive until constructor exit merely because they occur in a constructor.
Fresh local Box values can be borrowed or consumed under ordinary inference.
Reading an independent scalar before consumption does not retain a borrow.

## Field initialization and limits

Effect analysis preserves the set of definitely initialized fields at entry.
Cases may update those fields, including aggregate elements. A field read in a
subject, case expression or case body must already be initialized. A whole
object read still requires completion. Loops cannot first-initialize required
fields, including when a switch appears in their body.

A switch that first-initializes fields continues to use the separate constructor
initialization decision analysis, with its existing complete-field-set, default,
completion and expansion-budget requirements. Admitting ordinary switch effects
does not weaken those requirements. TDZ, case scoping, readonly, owner reuse,
captured-owner, constructor completion and source-error rules remain in force.

## Implementation and boundaries

`class_initialization_effects.cpp` owns effect-only control classification and
keeps loop/switch jump contexts separate. `class_initialization_leaves.cpp`
uses that analysis when a statement does not introduce fields. Original switch
ASTs stay inside their immediate constructor helpers, preserving lexical scopes
and local mutation; pure effects do not expand case suffixes. Ordinary source
checking and existing KIR/C++ lowering validate and emit the retained control.
No new transport schema, runtime or source memory-management requirement is added.

Entry-module classes can call imported source helpers. Existing public scalar
C++ and selected C ABI wrappers can expose their work; this does not add a
literal source-class ABI. Hosted owner/copy costs and separate freestanding/
real-time profiles are unchanged.

See [executed verification](verification/constructor-switch-effects.md).

[Handled source errors](cpp-constructor-catch.md) can compose with retained
switch/loop effects without widening the definitely initialized field set.
