# Rest candidates in overload groups

Ordinary named overload groups can combine fixed and rest declarations:

```ts
function size(...values: Array<int64>): int64 { return len(values); }
function size(value: boolean): int64 { return value ? 40 : 0; }

function result(): int64 {
  const values: Array<int64> = [20, 21];
  return size(true) + size(...values);
}
```

The [runnable example](../examples/rest-overloads.kirsrc) returns 42.

## Selection and argument ordering

The checker first removes candidates whose required fixed arguments, accepted
arity or spread positions cannot match. A spread supplies rest elements; it
cannot fill a fixed slot. Supplied fixed arguments are followed by at most
64 rest value/spread segments under the existing packing policy.

Candidates narrow left to right using exact types. A rest value matches its
element type; a dynamic spread matches the full `Array<T>` type. A
[fixed-array spread](cpp-fixed-rest.md) matches its exact element type instead.
Surviving candidates provide contextual types only when they agree. Typed empty arrays retain their
element evidence. Empty literal spreads and null callbacks need an agreed
context or an earlier discriminator; later arguments do not retroactively type
an earlier ambiguous expression. Use typed values where competing contexts
cannot agree.

For example, overloads on `head: int64, ...Array<int64>` and
`head: string, ...Array<string>` can select from the typed head before checking
the remaining elements and spreads. A typed `Array<string>` spread can select
among rest-only integer/string candidates even when that array is empty.

Exactly one candidate must remain. A fixed declaration has no automatic priority
over a rest declaration. `f(1)` is ambiguous if both `f(value: int64)` and
`f(...values: Array<int64>)` match. Return types, declaration order, conversions
and defaults do not break ties. Two matching rest-only declarations also leave
an untyped empty call ambiguous.

Actual expressions are checked once, and their lowering is reused when the
selected call packs its rest array. Runtime evaluation remains once from left
to right, including effectful spread sources. Unreached conditional calls still
perform no argument evaluation. Omitted fixed defaults execute only for the
selected target, in the existing declaration-site order; rest values require
every fixed slot to be supplied first.

## Fixed-arity values and publication

A fixed `f(values: Array<int64>)` and rest `f(...values: Array<int64>)` are distinct
source signatures, although both lower to one Array parameter. A typed array
value can select the fixed declaration; a spread can select the rest declaration.
Canonical duplicate signatures within the same fixed/rest mode remain errors,
including differences only in defaults or return types.

Contextual function references select fixed candidates only. Their complete
arity and ordinary owning-value ABI remain unchanged. Rest candidates do not
become variadic function pointers, and a group containing only rest candidates
cannot satisfy a function-value context.

Direct/local/default source publication, named/default/namespace imports,
renamed forwarding and star diamonds retain the same defining group. Source
publication creates no native public overload API. Explicit concrete C++/C
wrappers remain the native boundary.

## Representation, limits and verification

The frontend resolves overloads and packages rest values before KIR validation.
KIR receives ordinary fixed calls and automatically owned arrays. C++ uses the
existing array/call implementation and private target symbols. No new opcode,
runtime type dictionary, erased callable allocation or memory-management mode
is introduced. Ordinary string/array copy costs still apply.

Generic overload groups, native-binding groups, general runtime rest function
values and public native variadic APIs remain unsupported. Rest storage follows the
existing allocation policy and does not enable the nonallocating freestanding
profile. Existing declaration, type, ownership/alias and graph limits remain in force.

`TestCPPFrontendRestOverloads` compares 96 inputs across twelve scalar/string
families, with ten full arrays per family, against handwritten Go. It covers
head/rest and rest-only dispatch, typed empty spreads, mixed packs, same-ABI
fixed/rest declarations, fixed callback selection and independent copies through
source imports. A stateful native counter checks once-only ordering and
unreached calls; native C++/C clients exercise concrete wrappers and defining-file
defaults. Compiler success/rejection inputs cover ambiguity, signatures, spread
positions, type errors and 64/65-segment boundaries.

Koichiro precedes native compilation. ASan/UBSan and full Valgrind check native
programs and compiler success/rejection paths; LSan requires an independent
working positive control. Executed modes and results are recorded in
[compiler verification](koichiro-compiler-verification.md).

[Source method groups](cpp-rest-methods.md) share exact fixed/rest selection;
instance receivers are checked once before explicit operands.
