# Callbacks in generic value APIs

A named generic function can accept, return and invoke a callback whose
parameter and result types use its constrained type parameters:

```ts
function apply<T extends comparable, U extends comparable>(
  callback: (value: T) => U, value: T
): U {
  return callback(value)
}

function retain<T extends comparable>(
  callback: (value: T) => T
): (value: T) => T {
  return callback
}

function identity<T>(value: T): T { return value }

function result(): int64 {
  return apply(retain(identity<int64>), 42)
}
```

The [standalone example](../examples/generic-callbacks.kirsrc) also combines
returned callbacks, strings, dependent defaults and a fixed callback array.
It returns 42.

## Signatures and inference

Callback signatures are invariant: arity, each parameter type and the result
must agree exactly after substitution. Input and result types can be inferred
independently from an already typed callback. Nested callback signatures,
fixed arrays, owning arrays and copyable structural record slots are checked
recursively. A callback may return `void`; `void` is not a parameter type.

Symbolic callback slots require copyable value bounds. Numeric, integer,
signed/unsigned, floating, ordered and comparable constraints provide that
proof. An unconstrained parameter does not. Owners, references, tasks,
channels, shared/native handles, maps and other capabilities cannot be mixed
into a symbolic callback signature. Previously accepted concrete callback
profiles keep their existing rules. [Structural records with owning-array/function fields](cpp-copy-records.md)
are supported under the same recursive copy proof; they remain unavailable
to equality or comparable constraints.

This does not introduce runtime polymorphic function values. A
[generic function reference](cpp-generic-function-values.md) needs explicit
arguments, a complete callback context or declared type defaults. Inside a
constrained generic declaration, [scoped symbolic references](cpp-symbolic-function-references.md)
can use its declared and provably copyable parameters, including `identity<T>`.
A callback received as a typed parameter can also be forwarded, stored,
returned and called while its slot types remain symbolic. Inference does not look ahead to later call operands to specialize
an otherwise unresolved function reference; use explicit arguments or an
already typed callback. [Earlier checked operands](cpp-argument-context.md)
can provide a complete context for a callback placed after them.

## Dependent callback defaults

Trailing type defaults can describe callbacks using earlier constrained
parameters:

```ts
function empty<T extends comparable, F = (value: T) => T>(seed: T): [0]F {
  return []
}

function keep<T extends comparable, F = (value: T) => T>(seed: T, value: F): F {
  return value
}
```

Nested direct callback shapes are also permitted. Explicit type arguments
override defaults. Defaults resolve in the frontend to complete ordinary KIR
type arguments; they do not change the declaration's universal checks.
For example, `F` above remains unconstrained in the function body: its default
does not make `value(seed)` valid for every explicitly supplied `F`. Likewise,
a later callback default cannot use unconstrained `F` as a copyable slot merely
because `F` has a callback default. Self/forward references, insufficient
constraints and capability defaults reject at declaration time.

## Ownership and representation

Callbacks use the existing capture-free function-pointer representation.
Arguments and results retain ordinary value semantics, including independent
owning string/array copies. Returning a callback does not borrow a local
variable's storage. Typed null callbacks can use optional invocation or
coalescing; the examples and tests never invoke a null pointer directly.

KIR validates parameter scope separately from recognizing a callable shape.
A shared traversal checks callback types in parameters, results, local
declarations, nested expressions and type arguments against the enclosing
function's bounds. No new opcode, runtime type dictionary, closure allocation,
garbage collector or manual lifetime operation is added. Required value copies
can still allocate, and no throughput or allocation improvement is claimed.
Synchronous [generic anonymous captures](cpp-generic-arrows.md) retain checked
const environments. Escaping/mutable generic closures, generic callback-bearing record declarations,
foreign callback ABI contracts and public native template export remain
separate work.

## Verification

`TestCPPFrontendGenericCallbacks` checks deterministic KIR transport before
executing 1,280 input pairs across twelve integer, boolean, floating and string
families. Twenty-four complete values per type are compared with handwritten
Go: 368,640 observations per active native mode. Copies retain exact floating
NaN payload/sign and signed-zero bits, and every string byte, including NUL
and non-ASCII bytes. The matrix composes nested/returned callbacks, independent
copies, fixed/owning arrays, structural record slots, dependent defaults,
optional/coalesced invocation and source imports/re-exports.

Sixteen separate effect rows check trace `1231543687` with ten calls on reached
paths and zero calls otherwise. Twenty-six compiler inputs cover six accepted
graphs and twenty normally rejected cases. KIR tests independently check
recursive substitution, declaration scope, constraints and typed-use traversal.
Koichiro precedes native compilation; ASan/UBSan and full Valgrind cover generated
programs and compiler success/rejection paths. LSan requires its independent
leak control to work. Executed modes and availability are recorded in
[compiler verification](koichiro-compiler-verification.md).
