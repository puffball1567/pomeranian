# Native method reference-result projections

Named C++ instance/free/static imports can copy scalar/enum/fixed-array lvalue- or rvalue-reference results or discard
receiver-class reference results. The source function returns a value
or void; no native reference escapes the adapter.

```ts
import cpp { Create, Add, Read, Finish } from "references";

function result(): int64 {
  let value = Create(uint64(40));
  Add(value, uint64(2));
  const saved = Read(value);
  const copied = Finish(value);
  assert(saved == copied);
  return int64(copied);
}
```

Here `Add` invokes an actual `Number& operator+=(uint64_t) & noexcept` and
discards its result. `Read` copies a `const uint64_t&` while borrowing the owner.
`Finish` consumes its owner and copies the referenced integer before native
destruction. Both saved integers remain values. See the
[source](../examples/native-reference-results/main.kirsrc),
[header](../examples/native-reference-results/number.hpp) and
[discovery plan](../examples/native-reference-results/selections.json).

## Explicit result contracts

| `resultPassing` | Native result | Source result | Required `resultLifetime` |
| --- | --- | --- | --- |
| `const-ref-copy` | `const T&` | Copied scalar/enum/array `T` | `until-copy` |
| `ref-copy` | `T&` | Copied scalar/enum/array `T` | `until-copy` |
| `const-rvalue-ref-copy` | `const T&&` | Copied scalar/enum/array `T` | `until-copy` |
| `rvalue-ref-copy` | `T&&` | Copied scalar/enum/array `T` | `until-copy` |
| `receiver-ref-discard` | Receiver class `T&` | `void` | `until-discard` |
| `receiver-const-ref-discard` | `const` receiver class `T&` | `void` | `until-discard` |
| `receiver-rvalue-ref-discard` | Receiver class `T&&` | `void` | `until-discard` |
| `receiver-const-rvalue-ref-discard` | `const` receiver class `T&&` | `void` | `until-discard` |

Copy modes accept instance methods and free/static functions. Native owner
arguments retain their borrowing/consumption rules; [ownerless functions](cpp-native-free-values.md)
use their own value-copy profile, including static/global results. Receiver-discard
modes require an instance method. All calls require trusted nonthrowing contracts;
nonescape remains mandatory for borrowed inputs and native owners. Scalar copies include bool, all eight fixed-width integer
types, float and double. Native enums retain nominal identity. Bounded [fixed scalar/enum arrays](cpp-native-value-arrays.md) also retain value
semantics. Owning [string copies](cpp-native-strings.md) have their own nontrivial profile.
Owners, pointers and source references are not copied by this projection profile.

Catalogs put the two fields in the native contract. Discovery plans put them
on the selection, alongside an optional signature:

```json
{
  "name": "Read",
  "symbol": "native_ref_results::Alias::read_u64",
  "noEscape": true,
  "trustReason": "Reviewed scalar referent stays valid through the immediate copy.",
  "resultPassing": "const-ref-copy",
  "resultLifetime": "until-copy",
  "signature": {
    "parameters": [], "result": "u64",
    "receiver": "const", "receiverQualifier": "&"
  }
}
```

Discovery does not infer a projection when these fields are omitted. It checks
native result reference kind, constness and type; discard projections require
the receiver's class identity. Class/result aliases retain their declaration
scope. Private/deleted/throwing declarations and incompatible projections
reject. A signature's result is the projected source type, including `void`
when discarding. Native C++ checks the full original member-pointer signature.

## Lifetime and cost

Readonly calls borrow; mutable methods require writable bindings. An `&&`
receiver still consumes its owner. A referenced scalar is loaded into the
adapter's value result before the consuming parameter is destroyed. Discarded
references end inside the call and do not create another owner or source alias.
No allocation, reference count or native-class clone is added by projection.

The lifetime strings are explicit promises about external code. Native bodies
and generated programs still require their configured Koichiro checks. They do not
prove arbitrary library preconditions or make an invalid native call valid.
For example, the standard-library matrix constructs `std::optional<int64_t>`
engaged, reads its references before reset, and uses the copied integers after
reset. It also calls real `std::bitset<64>` shift/flip operations whose reference
results are discarded, without forwarding functions.

This is a value/void boundary, not general native reference variables, mutable
aliases or lifetime extension. Arbitrary class/view
copies, reference-valued source APIs and native exception translation remain
separate work. Existing ordinary foreign const-reference copy contracts without native owner
arguments retain their own profile.

See [executed verification](verification/native-reference-results.md).

## Rvalue result and receiver qualification

The native result's `&&` does not itself consume the receiver. An `&`-qualified
method returning `T&&` still borrows its receiver; an `&&`-qualified method
consumes it. These are independent parts of the exact C++ member signature.
Scalar and enum results become ordinary source values immediately. Mutable or
const receiver-class results are discarded, never promoted to a second owner.
No class move, clone, allocation or reference count is introduced by projection.

```ts
import cpp { Create, BumpR, PeekR, TakeU64 } from "references";

function result(): int64 {
  let value = Create(uint64(35));
  const saved = BumpR(value);
  assert(saved == PeekR(value));
  return int64(TakeU64(value));
}
```

`BumpR` returns `uint64_t&&` from an lvalue-qualified mutable method, so `value`
remains usable. `TakeU64` selects an rvalue-qualified method and consumes the
owner after copying its integer. See the
[public source](../examples/native-reference-results/rvalue.kirsrc),
[selection plan](../examples/native-reference-results/rvalue-selections.json)
and [rvalue verification](verification/native-rvalue-results.md).

Discovery resolves reference aliases before checking result kind. Lvalue and
rvalue modes cannot substitute for one another; constness, receiver class and
nonvolatile scalar/enum/fixed-array requirements still apply. A native reference must remain
valid until copied/discarded. The adapter cannot repair a dangling reference
returned by external code. Real `std::optional` rvalue dereference is exercised
only for engaged optionals; engagement is a reviewed external precondition.

## Free functions and static methods

The same four copy modes preserve a free/static function's exact `T&`,
`const T&`, `T&&` or `const T&&` result while exposing a scalar/enum/fixed-array source value.
When a native owner argument is present, its passing mode independently determines
readonly borrowing, mutable borrowing or consumption; several owners may be
passed. The copy completes inside the adapter, so no result alias survives.
Native owner arguments continue to require explicit `parameterPassing` entries
in structured catalogs. Discovery derives those entries from declarations.

```ts
import cpp { Create, Bump, StaticRead, StaticTake } from "references";

function result(): int64 {
  let value = Create(uint64(35));
  const saved = Bump(value, uint64(7));
  assert(saved == StaticRead(value));
  return int64(StaticTake(value));
}
```

Here `Bump` is a free function returning a mutable integer reference;
`StaticRead` and `StaticTake` select actual static methods. Public/private,
exception, type and result-projection checks still apply. Overloads require an
explicit signature selection. Receiver-discard modes do not identify an owner
in a free function and reject. Constructors, C linkage, functions without a
selected projection and omitted reference lifetimes reject. Ownerless scalar,
array and string calls use the [ordinary free-value profile](cpp-native-free-values.md),
including copied results from independently live static storage.

`until-copy` remains an external lifetime promise. In particular, a reference
into a native by-value parameter can already be dangling when the callee returns;
an adapter cannot repair it. A by-value argument is accepted only with a valid
result lifetime, such as a reference to independently live external storage or
another borrowed argument. The validation matrix uses independent storage for
its by-value case and never executes a dangling-reference example.

Real `std::get<I>(std::tuple<...>)` calls exercise all four reference categories
through explicit template catalogs. Template instantiation and overload
resolution remain native C++ operations. See the
[public example](../examples/native-free-reference-results/main.kirsrc),
[selection plan](../examples/native-free-reference-results/selections.json) and
[verification record](verification/native-free-reference-results.md).
