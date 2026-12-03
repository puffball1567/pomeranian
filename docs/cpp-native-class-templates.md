# Native C++ class-template specializations

`CppObject` can name a concrete C++ class-template specialization without a
handwritten C++ alias for each instantiation:

```ts
type Bank = CppObject<"registers.hpp", "example::RegisterBank",
  [uint16, CppValue<uint64, 4>]>;
```

The third argument is the ordered template argument list. A plain type supplies
a C++ type argument. `CppValue<T, literal>` supplies an explicitly typed constant.
The emitter produces a native type such as
`example::RegisterBank<std::uint16_t, static_cast<std::uint64_t>(4)>`.
The C++ compiler instantiates it and verifies the declared constructor/member
signatures and existing native-owner traits.

The [complete example](../examples/native-class-templates/main.kirsrc) imports
construct/read/write operations from an explicit catalog and returns `42`:

```ts
let bank: Bank = Create();
Write(bank, uint32(0), uint16(20));
Write(bank, uint32(1), uint16(22));
return int64(Read(bank, uint32(0))) + int64(Read(bank, uint32(1)));
```

This example is fixed-capacity C++ RAM storage. It does not implement volatile
MMIO or establish a freestanding/WCET profile.

## Arguments and identity

At most sixteen arguments are accepted. Type arguments use the existing closed
C++ mappings for fixed-width integers, bool, float32/float64, strings, supported
fixed arrays up to rank eight and direct scoped native enum types. Pointers,
resource handles, symbolic parameters and arbitrary C++ text are excluded from
this initial profile. Array elements retain the existing foreign value-array
restrictions; direct enum arguments do not widen array transport.

Constants use one fixed-width integer or boolean type and a representable
literal. Integer radix prefixes and separators normalize to canonical decimal;
signed minima and uint64 maxima are preserved. Bool constants require `true`
or `false`. General constant expressions and floating non-type arguments are
separate work. Aliases, including forward type aliases, may supply argument
types. `CppValue` is an argument marker, not a standalone stored value type.

```ts
type Defaulted = CppObject<"cell.hpp", "api::Cell", []>; // api::Cell<>
type Ordinary = CppObject<"cell.hpp", "api::Cell">;      // api::Cell
```

An explicit empty list and an omitted list remain distinct. The compiler does
not canonicalize C++ aliases or merge defaulted and explicitly spelled native
specializations. Reuse a common source alias/catalog identity for the same
binding. Type arguments use the existing fixed-value C++ mappings; target-width
aliases do not acquire additional nominal C/C++ ABI identity through this syntax.

## Ownership and bindings

The instantiated class uses the existing inline, move-only native owner wrapper.
There is no new per-object allocator, reference count, erased type box or manual
release operation. Moves and borrows retain their checked source identity;
different structured specializations cannot be substituted implicitly. Native
class bodies retain their own allocation and execution costs.

The language owner remains noncopyable even when the underlying C++ class is
copyable, including `std::array`. Underlying copyability alone is not rejected.
Source assignment still transfers this owner; it does not introduce an implicit
native copy operation or a copy-value native-class representation.
The native class must satisfy nothrow move construction/assignment and nothrow
destruction requirements. Constructor
nothrow traits and exact const/mutable member-pointer types are checked for the
instantiated class. This does not enable arbitrary nonmovable or
throwing classes. Readonly/mutable receiver rules and use-after-move rejection
remain in force.

The catalog's constructor `symbol` remains the qualified template base name;
its result type carries the specialization. Method symbols remain unqualified
member names. [Member specializations](cpp-native-member-templates.md) use the independent
callable template fields; constructor template selection remains unsupported. Use `kir.NativeObjectTemplateType(header, symbol, arguments)` to build
the structured type. Each argument uses the existing `ForeignTemplateArgument`
representation (`type`, or typed `constant`). An empty list is retained.
`NativeObjectTemplateInfo` returns a defensive copy of these arguments.

Explicit catalogs and reviewed native contracts are required. This increment
does not add automatic class-template header discovery or infer library safety
from a type declaration. Existing `CppObject<header,symbol>` identities and
bindings retain their previous encoding and behavior.

See [executed verification](verification/native-class-templates.md) and
[low-level implementation priorities](low-level-work-plan.md).
