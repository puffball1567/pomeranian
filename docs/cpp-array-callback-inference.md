# Generic callbacks in array algorithms

Pomeranian can specialize a named generic callback from the operands of a fixed
or owning array algorithm. This is frontend inference: emitted KIR contains
complete types, and generated C++ uses ordinary checked specializations.

```typescript
function identity<T>(value: T): T { return value; }
function duplicate<T>(value: T): [2]T { return [value, value]; }
function sum<T extends integer>(total: T, value: T): T { return total + value; }

const values: Array<int64> = [7, 14];
const copies = map(values, identity);        // Array<int64>
const pairs = flatMap(copies, duplicate);   // Array<int64>
const total = reduce(pairs, sum, 0);        // int64: 42
```

The same deduction applies to builtin array methods. Source imports/reexports
and capture-free module arrows resolve through the normal source graph.
A callback index, when present, supplies `int64` evidence. Comparator callbacks
receive two element operands. A reduction adds the seed's type as accumulator
evidence; a known accumulator type also supplies literal context to the seed.
The seed and all callback captures still execute at their original runtime
positions, exactly once.

The connected algorithms are `map`, `filter`, `flatMap`, `reduce`, `reduceRight`,
`every`, `some`, `findIndex`, `findLastIndex`, `countIf`, `forEach`, `findOr`,
`findLastOr`, `find`, `findLast`, `toSorted` and `toSortedBy`, subject to each
algorithm's existing fixed/dynamic input and result restrictions. Inference
adds no operation or element capability that the underlying algorithm lacks.

## Type selection

An explicit required prefix stays fixed while remaining slots infer from
operands. Without an explicit selection, evidence precedes fallback defaults.
A fully resolved explicit/default selection retains its established behavior.

```typescript
function keep<P, T>(value: T): T { return value; }
function defaulted<T = uint8>(value: T): T { return value; }

const texts: Array<string> = ["owned text"];
const a = map(texts, keep<int8>);  // P=int8, T=string
const b = map(texts, defaulted);   // T=string from input
```

Constraints, recursive copy-value proofs, callback arity and non-null checks
remain mandatory. An unconstrained symbolic type cannot gain copyability merely
by appearing in an algorithm. Inference does not inspect callback bodies, guess
a return-only type parameter, infer from an algorithm's desired result type,
or create a runtime polymorphic function value. Unresolved standalone generic
function references still need an explicit selection or a complete function
annotation. Overload selection and foreign/native callback ownership retain
their existing requirements.

The executable example is [array-callback-inference.kirsrc](../examples/array-callback-inference.kirsrc).
See [verification evidence](verification/array-callback-inference.md) for the
independent Go model, rejected cases and memory checks.

[Callback overloads and static references](cpp-array-callback-overloads.md) extend
operand-based selection to ordinary exact overload groups and class static
functions, while retaining ambiguity, default and nullable-getter checks.

[Immediate method callbacks](cpp-array-method-callbacks.md) also combine the
receiver's type evidence with collection operands without creating an escaping
bound-function object.

[Owning method callbacks](cpp-borrowed-callback-inference.md) use the same
operand evidence before constructing their private borrowed receiver transport.
They preserve receiver identity instead of taking a copy-value snapshot.

[Generic method overloads](cpp-method-overload-inference.md) use candidate-local
deduction and exact specialized parameter matching in immediate callbacks, for
both owning and copy-value receivers.
