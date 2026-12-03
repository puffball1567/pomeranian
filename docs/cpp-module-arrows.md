# Module-level generic arrows

A module-level `const` arrow can declare type parameters using the same bounds,
defaults and inference rules as an ordinary generic function:

```ts
export const identity = <T>(value: T): T => value

export const pair = <T extends comparable>(
  first: T, second: T = first
): [2]T => [first, second]

export const empty = <T = string>(): Array<T> => []
```

Parameters and the result require explicit types. Both expression and block
bodies work. Declarations resolve at compilation, including forward references
and recursion; their names remain immutable. Typed function references choose
a concrete specialization at the use site:

```ts
function result(): int64 {
  const apply: (value: int64) => int64 = identity
  return apply(pair(int64(42))[1])
}
```

The [executable example](../examples/module-generic-arrows.kirsrc) also uses an
integer-keyed generic Map update and returns 42 through the source CLI.

## Modules and default exports

Named imports, namespace imports, renamed exports and reexports retain the
original generic declaration. A source module may also publish an anonymous
generic arrow or anonymous generic function as its default:

```ts
export default <T extends comparable>(value: T): T => value
```

```ts
export default function<T>(value: T): T { return value }
```

The compiler supplies a private name that avoids every token already present
in the module. Source publication uses the existing module resolver; it does
not expose an uninstantiated template in the native library ABI.

## Type checks, captures and ownership

Ordinary constraints govern the body even if the function is never called.
For example, `T` without an integer bound cannot use integer arithmetic. Type
parameters end at the declaration boundary. Generic defaults retain declaration
order and concrete contextual inference takes precedence over a fallback type.
Omitted value defaults execute only at calls that omit them.

Local anonymous functions inside these declarations may inherit the enclosing
type parameters and use the existing checked immutable capture environment.
Their values remain synchronous and scope-bound when capturing. Captured
function arguments can first be saved in `const` bindings, using the same rules
as [anonymous functions inside named generics](cpp-generic-arrows.md).

[Module rest arrows](cpp-rest-arrows.md) support homogeneous rest and spread
arguments. [Scope-bound local rest arrows](cpp-local-rest.md) retain checked
immutable captures. A new generic parameter list on a local arrow remains
unsupported. Generic overload groups, value receivers, mutable/resource
captures, escaping
captured environments, unresolved freestanding templates and public C/native
template ABI remain outside this profile. Equivalent named and module-arrow
bodies use the same canonical KIR and existing C++ emission; no new IR opcode,
runtime closure allocation, reference counter or manual memory operation is
introduced. Owning values retain their ordinary independent copies and RAII
cleanup.

See the [verification report](verification/module-arrows.md) for complete-value
comparisons with handwritten Go, rejection checks and memory evidence.
