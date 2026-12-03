# Optional invocation of owning methods

Declared owning class methods and their scope-local bound identities support
optional invocation. These identities are known to exist, so the compiler
performs a normal checked direct call and discards its result:

```ts
class Counter {
  owner: Box<int64>;
  Before(value: int64): int64 {
    const previous = boxRead(this.owner);
    boxWrite(this.owner, value);
    return previous;
  }
}
function result(): int64 {
  const before = (new Counter(box(0))).Before;
  const alias = before;
  alias?.(42);
  return before(0);
}
```

This returns `42`: the optional invocation updates the retained receiver, and
the following normal invocation observes that state. Direct instance syntax
such as `counter.Before?.(value)` follows the same ownership rules.

## Ownership and evaluation

Ordinary method checking selects overloads, specializes type arguments, packs
rest/spread operands and supplies existing defaults. Its checked call then
enters KIR as a discarded direct invocation, preserving NoConsume, argument
passing modes and the existing receiver/argument staging rules. No function
pointer carrying an owning receiver is created.

Named receivers retain their original storage, fresh receiver expressions run
once, and bound aliases reuse their private captured owner. Readonly methods
retain readonly borrowing; mutation requires a mutable receiver. Concrete
resource arguments preserve their borrowed, mutable or consuming contracts.
Named-record partial consumption, live views, moved names and intervening
receiver transfers retain normal checks.

A method result is always discarded in optional-call syntax. A returned Box,
owning array, bounded token or native owner is destroyed at the end of that
call statement. It is not leaked or retained in a hidden callback container.
Use ordinary invocation when the result is needed. Conditional call statements
still execute only the reached branches.

## Nullability and limits

A declared method and an initialized immutable bound identity are non-null.
That evidence does not apply to a function-valued field or a getter returning
a nullable callable, even on a class that owns resources. Those calls retain
the normal runtime null test: arguments and defaults are suppressed when the
callee is null. Ordinary function-pointer ABI checks remain unchanged.

An optional-call expression cannot initialize a value, supply an arithmetic
operand or return a value. Captured generic type arguments are frozen when
binding; invocation cannot replace them. Scope-local bound methods retain
their restrictions on escape, recapture and dynamic target selection.

This adds no heap closure environment or reference count. Explicit owner
construction and returned owners keep their ordinary allocation costs.

See [bound owning methods](cpp-bound-owner-methods.md),
[CLI example](../examples/optional-owner-methods.kirsrc) and
[verification report](verification/optional-owner-methods.md).
