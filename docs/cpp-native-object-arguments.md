# Native C++ object reference arguments

Native owners can be passed as exact C++ `const T&` or `T&` arguments without
copying or moving their underlying objects. This works for free/static functions,
constructors, factories and instance methods. Application code retains ordinary
named imports and inferred borrowing:

```ts
import cpp { Make, Read, Copy, Same } from "cells";
type Cell = CppObject<"cells.hpp", "example::Cell">;

function CopyInto(target: Cell, source: Cell): void {
  Copy(target, source);
}

function result(): int64 {
  const source = Make(uint64(42));
  let target = Make(uint64(1));
  CopyInto(target, source);
  return Same(target, target) && !Same(source, target) ? int64(Read(target)) : int64(0);
}
```

`CopyInto` infers exclusive mutable borrowing for `target` and read-only borrowing
for `source`. The [complete example](../examples/native-object-arguments/main.kirsrc)
also constructs an independent snapshot from a reference and restores its value
into a mutable target.

## Binding modes and identity

| Native argument | Catalog `parameterPassing` | KIR ownership | Adapter expression |
| --- | --- | --- | --- |
| `const T&` for a native class | `const-ref` | `borrow` | `owner.get()` through a const wrapper reference |
| `T&` for a native class | `ref` | `borrow-mut` | `owner.get()` through a mutable wrapper reference |

Native owner arguments require an explicit passing-mode list matching all
parameters. Method lists retain the leading `receiver` slot. Scalar values and
scalar const-reference snapshots keep their existing modes. Scalar `T&`, volatile arguments and arbitrary raw pointers remain outside this
profile. [Consuming class arguments](cpp-native-consuming-arguments.md) add
by-value and rvalue-reference class passing.

An instance method keeps its existing `method`/`const-method` operation and
receiver qualifier. A free/static native function with owner arguments and a
scalar/native-enum/void result uses `objectOperation: "function"`. A native
owner-valued result uses `factory`. Explicit free-function template metadata can
select supported concrete instantiations for either free-call profile.

Exact native argument types feed function/member-pointer casts and constructor
invocability checks. No owner wrapper, class copy, reference count or erased
callable is allocated per borrowed argument. C++ receives the actual underlying
object's reference, so mutations and identity comparisons preserve that object.
Constructor checks establish invocability under the selected argument category;
native C++ performs constructor overload resolution.

## Lifetime and alias rules

Borrowed arguments keep their source owners live and reusable after the call.
Mutable arguments require writable bindings; `const` bindings cannot be passed
through mutable borrowing, including via inferred source helpers. Multiple
read-only arguments can name the same owner. Conflicting mutable/read-only or
mutable/mutable aliases within one expression reject. A moved source owner
cannot be borrowed afterward.

All operations require reviewed, stateful, nonthrowing, nonescaping contracts.
References must not be retained beyond the synchronous call or inside a returned
object. Independently owned results use the existing
[native value-result rules](cpp-native-owner-results.md). Ordinary explicit
ownership transfers and native `&&` receiver behavior remain unchanged.

Free functions can include their own declaration header independently of their
argument type headers. Constructors, factories and methods retain their existing
owner/header identity requirements. This adds native reference adapters, not
general source reference variables, lifetime syntax or pointer arithmetic.

## Header discovery

Clang discovery extracts ordinary complete class lvalue references and maps them
to the corresponding argument modes and ownership. Cross-namespace aliases,
aliases to references and aliases to const classes preserve their declaration
scope. Discovery still requires explicit reviewed `noEscape: true`; it extracts
signatures without inventing a lifetime proof.

General class-template header discovery,
reference-valued results, native exceptions and public owner ABI remain separate
work. Reviewed manual catalogs can name existing closed class-template owners.

See [verification](verification/native-object-arguments.md) and
[compiler architecture](compiler-architecture.md).
