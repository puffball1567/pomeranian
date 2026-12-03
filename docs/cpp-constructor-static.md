# Static property writes during class construction

Constructor initialization branches can use static setter properties alongside
field initialization:

```ts
class Counter {
  static set increment(value: Box<int64>) {
    boxWrite(value, boxRead(value) + 1);
  }
}

class Reading {
  value: int64;

  constructor(input: int64) {
    if (input >= 0) {
      let pending = box(input);
      Counter.increment = pending;
      this.value = boxRead(pending);
    } else {
      Counter.increment = box(0);
      this.value = 0;
    }
  }
}

function result(): int64 {
  return new Reading(41).value;
}
```

The [public CLI example](../examples/constructor-static/main.kirsrc) returns
`42`. Owners are automatically released; setter arguments retain ordinary
borrow/consume inference.

## Initialization and effects

A static property write is an ordinary call effect for the existing constructor
initialization analysis. Static writes may precede or follow first assignments
inside an accepted initialization branch. Nested blocks/conditionals, switch
initialization including fallthrough, local loops with break/continue, incoming
field updates and completing returns retain their existing profiles.

Class aliases and literal-string property selectors retain ordinary lookup.
Compound updates evaluate getter, RHS and setter in that order. Lazy boolean
and nullable-callable updates retain their ordinary reach/skip behavior.
Static properties do not create a constructor receiver or backing global field.

The compiler still requires the same fresh field set on each continuing branch.
A static setter call does not count as field initialization. Loops still cannot
first-initialize required fields. Field values read in setter arguments must
already be initialized; a whole-object snapshot or instance-method/getter read
requires a complete object. Type mismatches, TDZ reads, qualifier shadowing and
readonly writes retain their existing diagnostics.

Private initialization helpers keep the original local scopes. Fresh owner
locals can be borrowed mutably or consumed by static setters. Consumed owners
cannot be reused. Captured owner parameters retain the existing immutable
snapshot/NoConsume constraints; this increment does not authorize new mutable
or escaping capture forms. Owning strings, class copies and saved bound methods
retain independent value/snapshot behavior.

## Modules and limits

Classes remain entry-module declarations. Setter bodies can call imported
helpers, including through scoped namespace aliases. Concrete scalar root
wrappers can expose the resulting work through existing C++/selected C ABI
boundaries; no literal public class/property ABI is added.

Constructor completion, source-error, resource and metadata budgets are
unchanged. Static setters retain the existing supported argument profiles and
64-static-declaration class limit. This does not add generic/default/rest
setters, runtime static fields, general constructor error propagation or
source manual regions.

## Implementation

`class_initialization_leaves.cpp` and `class_initialization_effects.cpp` recognize
source static writes in initialization bodies and effect-only local control. The ordinary
constructor lowering still checks field dependencies and materializes scoped
helpers. `class_static_setters.cpp` then lowers those writes to the existing
checked calls/branches. KIR schemas, C++ emission and memory management are
unchanged.

See [executed verification](verification/constructor-static.md).

[Deferred calls](cpp-constructor-defer.md) can participate in the same
initialization leaves; a scalar read from a fresh local owner may be saved
before an ordinary static setter consumes that owner.
