# Native C++ owner-valued results

C++ free/static factories and instance methods can return native class values
into automatically destroyed inline language owners. The [complete example](../examples/native-owner-results/main.kirsrc)
creates a builder, consumes it into a different native packet type, explicitly
clones the packet and reads its value:

```ts
import cpp { Make, Add, Finish, Clone, Read } from "builder";
type Builder = CppObject<"builder.hpp", "example::Builder">;
type Packet = CppObject<"builder.hpp", "example::Packet">;

function Complete(builder: Builder): Packet {
  return Finish(builder);
}

function result(): int64 {
  let builder = Make(uint64(20));
  Add(builder, uint64(22));
  const packet = Complete(builder);
  const independent = Clone(packet);
  return int64(Read(independent));
}
```

`Finish` has an `&&` receiver and consumes its source owner. `Clone` has a
`const &` receiver and returns a separately owned native value. Neither requires
manual allocation/release. An explicit native clone does not enable copying the
language owner through ordinary assignment: assignment still transfers it.
Native class bodies determine what their returned objects own or share.

## Binding contracts

A free/static factory uses `objectOperation: "factory"`, an exact `CppObject`
result and the qualified function symbol. Instance methods retain `method` or
`const-method`, their receiver qualifier and exact native result type. Results
may have a different native class identity from the receiver. All native result
headers are included. Catalog owner identities retain their existing header and
structured specialization encoding; a factory's result uses its binding header.

```json
"contract": {
  "header": "builder.hpp",
  "symbol": "example::make_builder",
  "objectOperation": "factory",
  "effects": "stateful",
  "noThrow": true,
  "noEscape": true,
  "safety": "trusted",
  "trustReason": "Reviewed independent native value result; no caller references retained."
}
```

Factory parameters use the fixed scalar/native-enum value or const-ref
snapshot profile, plus [native class lvalue references](cpp-native-object-arguments.md) and
[consuming native class arguments](cpp-native-consuming-arguments.md). Explicit free-function `templateArguments` or structured
`templateSpecialization` can select a concrete factory instantiation; the native
class result carries its own specialization. The two identities are checked by
an exact C++ function-pointer cast. [Instance-member specializations](cpp-native-member-templates.md) use the same
structured callable fields. Arbitrary C++ source fragments remain invalid.

Native factories require C++ linkage and stateful, nonthrowing, nonescaping,
reviewed contracts. Instance receivers retain borrowing/consuming rules from
[receiver qualifiers](cpp-native-receivers.md). Underlying classes retain the
existing nothrow move/assignment/destruction requirements. The language owner is
noncopyable even when the native class is copyable. Native operations can still
allocate or perform class-defined work.

## Result transport and cost

Adapters use exact native function/member-pointer types, including the native
class result, argument types, receiver constness/qualifier and `noexcept`.
References, pointers, cv-qualified results and wrong specializations cannot be
substituted for the declared class value.

A private synchronous stack lambda initializes the owner's native member
directly from the returned C++ prvalue. This preserves guaranteed C++17 result
elision across the native call, owner construction and wrapper return. There is
no heap box, erased callable or additional reference count. Native xvalue
returns and consumed receiver parameters may still require native moves;
class-defined clone/move costs are not removed.

Returned owners compose with inference through helpers, temporary inputs,
reassignment and independent scope cleanup. A checked by-value call can replace
an owner using its previous value, for example `a = Clone(a)` or a consuming
helper returning the replacement. The result is evaluated before assignment;
argument alias/liveness checks remain active and direct `a = a` stays invalid.
Returning a value does not revive
a consumed receiver or permit owner storage in unsupported records/arrays.

## Discovery and current limits

Clang discovery maps complete ordinary class/struct results to automatic owners,
including free/static factories and instance results. Lexical and cross-namespace
aliases retain canonical class identity. Bounded declaration queries can recover
an external complete class used as a result. Existing exact signature probes
reject unavailable/destructive traits and mismatched native signatures.

Discovery extracts signatures; reviewed safety/effect/non-retention promises
remain explicit. Selecting a factory requires `noEscape: true`. General class-
template discovery, reference/pointer results, native exceptions, public native owner ABI,
aggregate owner storage and nonmovable objects remain separate work. Existing
explicit class-template result catalogs remain usable.

See [executed verification](verification/native-owner-results.md).
