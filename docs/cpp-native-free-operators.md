# Native C++ free operator bindings

Reviewed imports can bind addressable C++ free operators in namespaces or the
global namespace. A custom C++ forwarding function is not required:

```ts
import cpp { Create, Add, Read } from "operators";

function result(): int64 {
  const first = Create(uint64(20));
  const second = Create(uint64(22));
  return int64(Read(Add(first, second)));
}
```

`Add` selects `free_ops::operator+(const Number&, const Number&) noexcept`.
The result is an automatically destroyed native owner. See the
[source example](../examples/native-free-operators/main.kirsrc),
[native header](../examples/native-free-operators/number.hpp) and
[discovery selections](../examples/native-free-operators/selections.json).

## Declaration and selection

A catalog uses the existing `factory` operation for native-owner results and
`function` for scalar, enum or void results. The `symbol` is a complete native
name such as `free_ops::operator+` or global `operator<`. At least one operand
must be a native owner. Passing modes remain explicit: `const-ref`, `ref`,
`value`, `rvalue-ref` and `const-rvalue-ref` retain their existing ownership
meaning. Scalar operands use the existing value/const-reference snapshot rules.
Scalar-left and scalar-right overloads are distinct signatures.

Clang discovery selects ordinary free operator declarations, using explicit
signatures to distinguish overloads. Existing native aliases, argument categories,
result typing, deletion and nonthrowing checks apply. No additional source
syntax or KIR operator expression is introduced. Imports remain named calls.

The adapter takes an exact function pointer, for example:

```cpp
using native_function_type = Number (*)(const Number&, const Number&) noexcept;
auto native_function = static_cast<native_function_type>(&free_ops::operator+);
```

Native C++ resolves the declaration and checks argument types, result, exception
specification and accessibility. Bodies retain their real C++ semantics. Only
canonical operator spellings and ordinary identifier namespace components are
accepted. Type names, constructors and ordinary non-object foreign calls retain
their previous symbol validation. Member-only assignment, call, subscript and
conversion names cannot be bound as free operators. Arbitrary C++ text and
inline template text reject.

## Native templates and standard library

Explicit catalogs reuse structured type/constant template arguments. Leaving
those fields empty permits C++ to deduce a function-template specialization from
the exact destination function-pointer signature when native C++ can do so.
Automatic discovery of arbitrary free operator templates remains separate work.

The verification imports `std::bitset<64>` and `std::operator&`, `std::operator|`
and `std::operator^` directly from `<bitset>`. Deduced targets and an explicit
`64` constant specialization both return the real native bitset type. No custom
C++ header, alias or forwarding function is needed. An explicit native descriptor
can be written as:

```ts
type Bits = CppObject<"bitset", "std::bitset", [CppValue<uint64, 64>]>;
```

## Lifetime and evaluation

Borrowed operands retain their existing identity. Mutable arguments require
writable bindings and reject conflicting borrows/consumption. Value and rvalue
arguments consume source bindings; C++ retains its actual move/destruction
behavior. The native argument adapter forwards existing storage without adding
a by-value wrapper move. Native by-value parameters can still move, and ordinary
source helper parameters retain their separate by-value boundary.

Owner-valued results use direct prvalue construction and automatic cleanup.
Returning or replacing an owner after borrowing its old value uses the existing
checked lifetime path. No new allocator, registry, erased dispatch or reference
counter is introduced by naming a free operator. The native body may allocate
according to its real implementation.

These imports are eager calls. Importing `operator||` or `operator&&` does not
create short-circuit source syntax: every argument expression executes before
the native function is entered. Existing source logical operators keep their
own short-circuit semantics.

## Remaining scope and verification

This adds addressable ordinary free declarations and explicit template bindings.
It does not implement general native infix/ADL lookup, hidden friends lacking an
addressable namespace declaration, enum-only operator bindings, reference-valued
results, arbitrary conversions or unrestricted operator-template discovery.
Reviewed effect/non-retention/ownership contracts and fresh Koichiro checks remain
mandatory; declaration matching does not invent an implementation safety proof.

Use the public binding tool with `examples/native-free-operators/selections.json`
and include directory `examples/native-free-operators`, then pass the generated
catalog to `pomec -cpp-bindings`. Check the header and generated C++ with Koichiro
before native compilation. See [executed verification](verification/native-free-operators.md).
