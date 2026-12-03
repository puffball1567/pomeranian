# Handled source errors during class initialization

Constructor initialization branches can use an internally handled `try/catch`
to compute local values before assigning required fields:

```ts
class Reading {
  value: int64;

  constructor(input: int64) {
    if (input > 0) {
      let total = input;
      try {
        if (input == 7) { throw 35; }
        total++;
      } catch (code) {
        total = code + 7;
      }
      this.value = total;
    } else {
      let total = 40;
      try { throw 2; }
      catch (code) { total += code; }
      this.value = total;
    }
  }
}

function result(): int64 {
  return new Reading(7).value;
}
```

The [public example](../examples/constructor-catch/main.kirsrc) returns `42`.
Source errors retain their existing `int64` code representation. A handler may
update its own catch binding, local values and fields initialized before entry.
Nested handlers, a rethrow caught by an enclosing protected scope, loop/switch
jumps and lexical deferred calls preserve their ordinary behavior.

## Scope and captures

A catch name binds only inside its handler. It shadows an outer name without
capturing that outer value into an initialization helper, including when the
outer name is a Ref or is still in its temporal dead zone. The protected body
still sees the outer scope. A genuine protected-body reference dependency keeps
the existing capture/lifetime restrictions.

Catch-local bindings stay local. A nested function may snapshot an initialized
constant derived from the catch code under the ordinary callable capture rules.
Mutable/escaping capture environments are not introduced.

## Initialization and ownership

Effect analysis preserves the definitely initialized field set at protected
entry. Complete normal/recovered first-field groups now use the separate
[initialization-join profile](cpp-constructor-try-fields.md). Incomplete
exceptional joins remain rejected. Reading an uninitialized field in either
body or handler, or reading the whole object before completion, remains rejected. Loops likewise
cannot first-initialize required fields through a handler.

Fresh owners declared inside a protected body release on normal exit and on
source-error unwinding. Handler-local owners have the handler's ordinary
lifetime. Deferred arguments retain independent snapshots; scope cleanup runs
before entering the handler and when a loop jump leaves a scope. A nonthrowing
cleanup may handle its own errors, but deferred cleanup may not let an error
escape.

Exceptional joins that consume or rebind an owner visible before `try` remain
outside the existing KIR profile. Constructor helpers keep their established
snapshot/NoConsume constraints. The extension does not allow constructor errors
to escape, add arbitrary error types, `finally`, general throwing callbacks,
native exception translation, or source manual memory management. Native and
allocator exceptions are not source error codes.

## Modules and implementation

Imported source helpers may raise codes that construction handles locally.
Concrete public C++ and selected scalar C ABI wrappers remain nonthrowing and
keep the internal source-error representation out of their headers. No literal
public source-class ABI is added.

`class_initialization_effects.cpp` carries loop, switch and handled-error
contexts through retained control. It admits explicit throws only under a
lexically enclosing handler and includes the handler's catch name among local
bindings. Ordinary source effect inference independently rejects escaping errors.
`local_arrows.cpp` excludes handler-local names from lexical environment
requirements while retaining protected-body dependencies. Existing constructor
lowering, KIR error/ownership checks and C++ emission perform the remaining work.
No new transport operation, runtime or per-object tracking is added.

This is the hosted source-error profile. Ordinary exception allocation, string
copies and user cleanup costs remain; no freestanding or whole-program bounded
execution-time guarantee is implied.

See [executed verification](verification/constructor-catch.md).
