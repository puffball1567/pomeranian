# Discovering native class operations

`pomeranian-bindings` discovers selected public constructors and methods from
non-template C++ classes/structs, including public nested classes and public class aliases and emits the existing inline-owner catalog
contracts. Types, constness, argument lists and nonthrowing specifications come
from Clang. Safety/effect/non-retention promises remain explicit reviewed inputs.
The generated adapters are syntax-checked by the same Clang before output.

```json
{
  "version": 1,
  "library": "counter",
  "header": "counter.hpp",
  "functions": [
    {
      "name": "Create",
      "symbol": "demo::Counter::Counter",
      "noEscape": true,
      "trustReason": "Reviewed nonthrowing move-only owner."
    },
    {
      "name": "Read",
      "symbol": "demo::Counter::read",
      "noEscape": true,
      "trustReason": "Reviewed synchronous observation with no retained references."
    }
  ]
}
```

Application code uses the generated functions normally:

```ts
import cpp { Create, Has, Read, Add } from "counter"

function result(): int64 {
  let counter = Create(20)
  if (!Has(counter)) { return -1 }
  Add(counter, 22)
  return int64(Read(counter))
}
```

The native object is stored inline in the existing move-only owner. Its C++
destructor runs automatically on scope exit, return, discarded temporaries and
replacement. Calls infer read-only or exclusive mutable borrowing from the
discovered method. Copy/consume checks remain enforced by KIR; application
code does not release or delete the object. This adds catalog generation, not
native `new Counter()`/`counter.read()` syntax. Named imports remain wrappers
such as `Create`/`Read`/`Add`, with inferred result types.

## Overloads and lifetime rules

Copy/move special constructors are excluded from callable import selections:
they implement automatic ownership. Ordinary constructor overloads use the
native signature's `void` result, for example:

```json
"signature": { "parameters": ["u64"], "result": "void" }
```

Method signature selectors list only native arguments, excluding the synthetic
owner receiver. For matching const/nonconst overloads, select explicitly:

```json
"signature": { "parameters": [], "result": "u64", "receiver": "const" }
```

`receiver: "mutable"` selects the nonconst method. `parameterPassing`, when
specified in a selection signature, contains `value` or `const-ref` for each
native argument; it excludes the owner receiver. For example:

```json
"signature": {
  "parameters": ["f64"], "result": "void",
  "parameterPassing": ["const-ref"]
}
```

This selects a constructor taking `const double&`. The generated wrapper takes
an independent scalar value and borrows that snapshot during the native call.
It does not expose a reference to the application's variable. A native class
may retain a copy, but the reviewed noescape contract forbids retaining the
snapshot's address. See [native scalar bindings](cpp-native-scalars.md).
Scoped [native enums](cpp-native-enums.md#native-objects-and-switches) can also
cross constructor/method arguments and value results with their exact identity.
Their const-reference modes borrow the same independent wrapper snapshots.
Lvalue/rvalue-qualified members preserve their exact `&`/`&&` receiver contract;
`&&` consumes the language owner. Qualifier-based overload selection is described
in [native receiver qualifiers](cpp-native-receivers.md).

An ordinary public static scalar function uses the free-function profile,
including its effects and const-reference rules, without a receiver.

Live Clang discovery accepts `noexcept(condition)` on supported instance
methods, [scalar conversion operators](cpp-native-scalar-conversions.md), and
static functions in the existing free-function profile.
The emitted pointer preserves the selected overload's
constness and ref qualifier. Discovery succeeds only when Clang accepts that
exact pointer as nonthrowing. Pass the same `-D` definitions at discovery and
build time, for example `-D POME_METHOD_NOTHROW=1`. AST-only discovery and
constructors retain their existing exception
specification requirements. See the
[computed method verification](verification/computed-method-noexcept-discovery.md).
Static calls with owner and reference bindings are covered by the
[computed value verification](verification/computed-value-noexcept-discovery.md).

Object constructors and instance methods require `noEscape: true` and stateful
effects. Constness does not establish purity or non-retention. These remain
trusted promises, not automatically inferred Koichiro proofs. The generated owner
prohibits copying even when the underlying native class is copyable. C++ traits
require nonthrowing moves and a public nonthrowing
destructor. Exact constructor invocability and member-pointer signatures are
checked by the real compiler. Incompatible, inaccessible, deleted or
immovable selections reject without partial catalog output.

## Current limits

Instance arguments/results accept booleans, all eight fixed-width integers,
float32, float64 and supported scoped native enums, with void results allowed.
Complete ordinary class value results also map to automatic native owners;
free/static factories, method results and alias identities are described in
[native owner results](cpp-native-owner-results.md).
Scalar arguments can use values
or read-only references. Native class arguments accept
[read-only/mutable lvalue references](cpp-native-object-arguments.md) and
[consuming value/rvalue forms](cpp-native-consuming-arguments.md), including
aliases retaining their lexical declaration scope. The
[string](cpp-native-strings.md), [fixed array](cpp-native-value-arrays.md), and
[reference result](cpp-native-reference-results.md) profiles describe the
supported adaptations for those types. Static functions use the
[free value profile](cpp-native-free-values.md). Generic class and member
templates, inherited member discovery, arbitrary layouts, public owner ABI,
and volatile receivers remain outside this profile. Explicit public default
constructors are eligible for discovery.

Public nested class and class-alias selection retain canonical identities and
ancestor access rules. See [nested class discovery](cpp-native-nested-classes.md)
for alias-qualified constructors, static functions, nested enums and limits.

Namespace-filtered Clang queries avoid dumping unrelated standard-library
definitions. Separate target probes and bounded alias queries retain exact
scalar mappings. Consecutive JSON declaration dumps are normalized privately;
the catalog generator's public AST transport still requires one translation
unit. All declaration captures share the existing 64 MiB budget and two-minute
deadline. Ambiguous global record dumps reject conservatively. A Clang
redeclaration query recovers top-level C linkage instead of guessing from name
mangling. No persistent AST cache or manual source-memory syntax is introduced.

The [runnable example](../examples/native-class-discovery/main.kirsrc) and its
[selection plan](../examples/native-class-discovery/selections.json) use
automatically released, checked nothrow native storage. See
[header discovery](cpp-header-discovery.md) for CLI options and
[verification](verification/class-discovery.md) for executed evidence.

Concrete [member templates](cpp-native-member-templates.md) can be bound through
manual catalogs; generic member-template discovery is still separate work.
