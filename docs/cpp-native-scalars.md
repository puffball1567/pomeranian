# Scalar arguments and results for native classes

Native constructor and instance-method catalogs accept boolean, int8/int16/
int32/int64, uint8/uint16/uint32/uint64, float32 and float64. Instance methods
return one of these values or void. Both explicit catalogs and
[Clang class discovery](cpp-class-discovery.md) use the same KIR validation and
C++ emitter.

For example, a native move-only class can provide:

```cpp
explicit Cell(const double& value) noexcept;
double read() const noexcept;
void set(const double& value) noexcept;
```

The source calls its catalog functions without manual memory management:

```ts
import cpp { Create, Read, Set } from "cells"

function result(): int64 {
  let input = float64(20)
  let cell = Create(input)
  input = float64(22)
  Set(cell, input)
  return Read(cell) == float64(22) ? 42 : 0
}
```

The scalar enters an independent by-value wrapper parameter. A `const-ref`
contract passes a const reference to that parameter for the duration of the
native call. Later changes to the source variable cannot change a value copied
into the class. A class must not retain the parameter's address: `noEscape`
remains an explicit reviewed contract. This facility does not introduce source
references or escaping native borrows.

Discovery signature selectors list native arguments only, while catalog
`parameterPassing` lists all wrapper parameters. A constructor taking one
`const double&` therefore uses `["const-ref"]` in both; a setter uses
`["const-ref"]` in its selection and `["receiver","const-ref"]` in its catalog.
When the list is omitted, native scalar arguments use values. Immutable/exclusive
receiver ownership remains separate from these scalar passing modes.

Methods use exact `noexcept` member-pointer types. Constructors delegate ordinary
overload resolution to C++ and assert nonthrowing constructibility for the
actual argument types. Read-only references explicitly cast the snapshot to
`const T&`, preventing an incidental mutable `T&` overload from winning.

The existing floating profile requires IEEE binary32/binary64 and rejects
incompatible fast-math settings, including unused floating native signatures.
Transport tests compare raw words, including signed zero, infinities, subnormals
and NaN encodings. No extra arithmetic or NaN canonicalization is introduced by
the adapter. This is a transport check; it does not promise that arbitrary
external C++ computations preserve NaN payloads.

Native objects remain inline, move-only and automatically destroyed. This
extension adds no wrapper heap allocation, reference counter, user lifetime
annotation or delete/free operation. It retains the existing hosted-only,
private-owner restrictions. Mutable scalar references, automatic member-template discovery and arbitrary
class layouts remain separate work. Explicit [rvalue snapshot arguments](cpp-native-snapshot-arguments.md),
[reference-result copies](cpp-native-reference-results.md), [native strings](cpp-native-strings.md),
[fixed arrays](cpp-native-value-arrays.md) and [owner arguments](cpp-native-object-arguments.md)
have their own contracts. See the
[verification report](verification/native-scalars.md) for the executed corpus
and memory checks.

Explicit concrete [member template bindings](cpp-native-member-templates.md)
compose with these scalar argument and receiver rules.
