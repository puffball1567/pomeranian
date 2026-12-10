# Native C++ receiver qualifiers

Native bindings distinguish unqualified members, lvalue-qualified `&` members
and rvalue-qualified `&&` members, independently of receiver constness. These
qualifiers are native C++ signature data, not additional application syntax.

| Native declaration | Catalog operation | `receiverQualifier` | Language ownership |
| --- | --- | --- | --- |
| `T read() const noexcept` | `const-method` | omitted | Read-only borrow |
| `T read() const & noexcept` | `const-method` | `&` | Read-only borrow |
| `void add(T) & noexcept` | `method` | `&` | Exclusive mutable borrow |
| `T finish() && noexcept` | `method` | `&&` | Consume owner |
| `T finish() const && noexcept` | `const-method` | `&&` | Consume owner |

An omitted qualifier retains the existing exact unqualified member-pointer
contract. It does not act as a wildcard. The generated C++ pointer-to-member
includes constness, the qualifier, argument types and `noexcept`. The real C++
compiler verifies the selected declaration. Constructors, free/static functions
and enum members cannot carry receiver qualifiers.

## Calling and forwarding

The [runnable example](../examples/native-receivers/main.kirsrc) uses ordinary
named imports:

```ts
import cpp { Create, Read, Add, Finish } from "counter";
type Counter = CppObject<"counter.hpp", "example::Counter">;

function Complete(counter: Counter): uint64 {
  return Finish(counter);
}

function result(): int64 {
  let counter = Create(uint64(20));
  Add(counter, uint64(22));
  const observed = Read(counter);
  const completed = Complete(counter);
  return observed === completed ? int64(completed) : int64(0);
}
```

`Complete` infers consumption from its call to `Finish`. Reading or consuming
`counter` again after that call rejects. An ordinary lvalue borrow keeps the
owner available; mutable borrows retain readonly/alias restrictions. Rvalue
calls can consume temporary owners directly. A consumed source binding can be
reinitialized through the existing ownership rules.

For either const or mutable `&&`, the wrapper takes ownership by value and
invokes the native member on `std::move(owner.get())`. Its owned native object
is destroyed automatically afterward. `const &&` does not imply that the source
owner remains usable. Native `&&` alone does not prove that a method moves its
fields; consuming it is the language boundary contract. No second wrapper
allocation, hidden clone, reference count or user release operation is added.
The native class retains the existing nothrow move/destructor requirements.
A move can still perform work defined by that class.

Scalar/scoped-enum, void and [native owner values](cpp-native-owner-results.md)
are connected, with the existing scalar value/const-ref argument profile. Native
references returned from an rvalue
would require explicit lifetime handling and remain rejected.

## Header discovery and overload selection

Discovery records the qualifier reported by Clang. For an overload group,
combine receiver constness with the native qualifier:

```json
"signature": {
  "parameters": [],
  "result": "u64",
  "receiver": "mutable",
  "receiverQualifier": "&&"
}
```

The qualifier selector is optional; omission filters neither category. If both
lvalue and rvalue overloads otherwise match, selection remains ambiguous and
rejects. The resolved catalog always records the exact selected qualifier.
This differs from omission in an already resolved catalog, which means an
unqualified native member. Malformed qualifiers reject without partial output.

Declarations and catalogs retain explicit reviewed nonescape, nonthrowing and
stateful contracts. Clang discovery extracts signatures, not safety proofs.
Koichiro checks precede native build/execution in verification. General source
reference categories, raw pointers, volatile members, rvalue-reference arguments,
reference-valued results, native exceptions and inherited-member discovery
remain separate work. See [verification](verification/native-receivers.md).
