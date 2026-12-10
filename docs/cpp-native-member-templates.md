# Explicit native member template bindings

Reviewed C++ catalogs can select concrete specializations of instance-member
templates. Ordinary `method`/`const-method` contracts accept the same structured
`templateArguments` or `templateSpecialization` fields as native free calls.
Application code keeps ordinary named imports:

```ts
import cpp { Create, Read, Write, Clone, Take } from "cell";

function result(): int64 {
  let first = Create(uint64(20));
  Write(first, uint64(21));
  const copy = Clone(first);
  return int64(Read(first) + Take(copy));
}
```

Here `Read` names a concrete `Cell::read<std::uint64_t>()`, `Clone` returns an
automatically owned native value, and `Take` calls an `&&`-qualified member and
consumes its source owner. See the [complete example](../examples/native-member-templates/main.kirsrc),
[native header](../examples/native-member-templates/cell.hpp) and
[binding catalog](../examples/native-member-templates/bindings.json).

## Structured specialization

Type-only selection uses `"templateArguments": ["u64"]`. Mixed type/constant
selection uses an ordered list, for example:

```json
"templateSpecialization": [
  { "kind": "type", "type": "u64" },
  { "kind": "constant", "type": "u64", "value": "18446744073709551615" },
  { "kind": "constant", "type": "bool", "value": "true" },
  { "kind": "constant", "type": "i64", "value": "-9223372036854775808" }
]
```

The fields are mutually exclusive and limited to sixteen entries. Types follow
the existing closed native function-template value profile: primitive scalars,
strings and supported fixed value arrays. Constants are canonical decimal fixed
integers or `true`/`false`, checked against the specified type. Native owner types
and raw C++ text are not accepted as callable template arguments.

The method `symbol` remains an unqualified identifier. Class-template arguments
remain part of the `CppObject` type and are independent of member-template
arguments. Ordinary classes and existing closed class-template owners both use
this path. Constructors do not accept callable-template fields.

## Native checking and lifetime

The generated adapter takes the address of the explicitly specialized member and
casts it to the complete native member-pointer signature. Return type, argument
categories, constness, receiver qualifier and `noexcept` remain exact. The real
C++ compiler performs instantiation, constraint checks and overload resolution;
a mismatched, deleted, inaccessible or throwing specialization rejects.

Non-template methods retain their previous target spelling. Explicit template
selection cannot silently fall back to an ordinary overload of the same name.
Omitted trailing native template arguments may use their C++ defaults. A dedicated
empty `method<>` selector is not yet represented by the callable fields.

Existing receiver and native argument contracts still control borrowing and
consumption. Mutable methods need writable bindings; `&&`/`const &&` receivers
consume, and source helpers infer those obligations. Native class value arguments
retain their existing consuming adapter. Owner-valued results retain direct
prvalue initialization, automatic destruction and existing replacement rules.
No template dictionary, type erasure, alias wrapper or manual release is added.

Consuming receivers retain their existing by-value wrapper boundary; the native
class's move/copy/allocation behavior is not erased by specializing a method.
The reference workload preserves that same boundary when measuring native moves.

## Discovery boundary

This adds concrete manual-catalog bindings. Automatic extraction/instantiation of
arbitrary member templates from headers remains separate work. The discovery
tool continues rejecting generic member selections until a concrete signature can
be established. Source generic method declarations, constructor-template selection,
reference-valued results, native exceptions and public owner ABI remain separate
capabilities. Reviewed nonthrowing/effect/non-retention contracts and Koichiro gates
remain mandatory.

See [executed verification](verification/native-member-templates.md).
