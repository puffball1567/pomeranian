# Local type aliases

Functions and explicit braced blocks may declare transparent type aliases.
Aliases resolve in declaration order and may refer to earlier visible aliases
and the enclosing function's type parameters.

Positional tuple aliases use the same checked element types as direct tuple
annotations. A declaration such as `type Pair = [T, T,]` can use an enclosing
copyable type parameter. [Tuple aliases](cpp-tuple-aliases.md)

```ts
function copy<T extends comparable>(value: T): T {
  type Element = T
  type Packet = { values: Array<Element>, lookup: Map<string, Element> }
  type Callback = (value: Element) => Element

  const packet: Packet = {
    values: [value], lookup: mapSet(new Map<string, Element>(), "item", value)
  }
  const visit: Callback = (item: Element): Element => item
  return visit(arrayRead(packet.values, 0).value)
}
```

The aliases introduce no runtime object, heap allocation, new type identity
or KIR opcode. Parsing resolves them to ordinary canonical types; existing
type, generic-copy, ownership and allocation-profile validation then applies.
Naming a resource, reference or unbounded type parameter does not turn it
into a copyable value. Nominal class identity is preserved.

The [runnable example](../examples/local-type-aliases.kirsrc) combines local
generic aliases with a callback, owning containers and a nested Boolean alias;
its scalar entry returns `42`.

## Scope and use

A nested block may shadow an outer **local** alias. Leaving the block restores
the outer meaning. Aliases are also available while parsing nested arrow
signatures/bodies, typed literals, generic call arguments, fixed array types
and layout query type arguments. They cannot be referenced from another
function or from outside their lexical block. Switch case bodies require
explicit braces for local declarations, as for ordinary local bindings.

Local numeric and complex aliases support the existing constructor/conversion
forms. Runtime callable bindings retain precedence when a local type name is
also used as a value-call name. A nominal class alias can be used in a typed
declaration, `new` and qualified static member access.

## Class-qualified members

Local aliases preserve the declared class's static methods, getters and typed
readonly constants. Dot and string-literal keys, exact overloads, defaults,
function values and optional calls retain their ordinary class rules:

```ts
function result(): int64 {
  type Local = FixedRow
  type Again = Local
  type Pair = [Again.width]int64
  const values: Pair = [20, 22]
  const row = Local["make"](values)
  const sum = Again.sum
  return sum(row.values[0], row.values[1])
}
```

Here `FixedRow` declares a static readonly `width`, static `make` method and
static getter `sum` returning a function. The complete
[runnable example](../examples/local-class-aliases.kirsrc) returns `42`.
An overloaded method reference needs a complete function-type annotation.
[Known optional calls](cpp-optional-known-calls.md) can select fixed-arity,
non-generic static overloads directly from their arguments and apply defaults.
Nested aliases can select a different class; leaving the block restores the
outer class. An inner non-class alias masks the outer qualifier rather than
falling back to it. Pure static reads inside arrows do not create a runtime
capture; actual captured owning values keep the existing snapshot policy.

Class qualification in runtime value expressions rejects a same-name runtime
binding, including parameters, module constants, local temporal dead zones and
names captured by lifted arrows. Rename the type alias or value binding to
make the intended receiver unambiguous. This profile does not reinterpret a
value binding as the class's static namespace.

Array bounds remain module-constant expressions. A local numeric alias can
name a conversion inside a bound; it does not make runtime local values
constant. Class aliases may qualify module-folded static readonly constants
inside fixed-array bounds and `stringToBytes` widths; these type-only contexts
resolve alias bindings independently of local runtime values. Static getters
and runtime method calls do not become compile-time expressions.
`sizeOf`, `alignOf` and `offsetOf` accept local aliases as their
ordinary type operands. This does not add layout queries to the separate
compile-time array-bound evaluator.

## Limits

- Aliases must be declared before use. Local forward references and recursive
  definitions are rejected. A pending inner definition masks the outer type
  even inside an array bound; it cannot reuse the outer class qualifier or
  numeric conversion to resolve itself. Module constant values remain separate:
  a local `type Size = [Size]int64` may use a module `const Size: uint8 = 2`.
- A block cannot declare the same alias twice. This profile does not shadow
  module types or runtime callables, imported namespaces or enclosing generic
  parameters. Module constants remain in the separate value namespace.
- `type Name<T> = ...` generic alias declarations remain pending. Local aliases
  can use an enclosing generic function's constrained `T` directly.
- Each scope permits at most 256 aliases, each parser at most 1,024 alias
  declarations and 1 MiB of stored alias encodings. An individual alias encoding
  is limited to 64 KiB. Existing array/record/function shape limits still apply.
- Public named type export and additional nominal ABI contracts are not
  enabled by local aliases.

The limits reject through ordinary compiler diagnostics. They do not execute
an invalid native program to enforce a bound. The source progress catalog and
[verification report](koichiro-compiler-verification.md) distinguish this usable
scope from complete named-type support.
