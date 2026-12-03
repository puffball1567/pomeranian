# Sorting with borrowed receivers

Fixed arrays and `Array<T>` accept a retained owning method or a local arrow
capturing it in both `toSorted(compare)` and `toSortedBy(key)`:

```ts
let ranker = new Ranker(box(0));
const values: [3]int64 = [22, 20, 21];
const ordered = values.toSorted(ranker.Compare);
const stable = ordered.toSortedBy(ranker.Key);
return stable[0] + stable[2];
```

The [complete example](../examples/borrowed-sort.kirsrc) returns `42` and releases
the receiver automatically at scope exit. A saved const method binding may
instead retain an independently constructed receiver; local immutable arrows
can borrow that binding, add independent value captures or use several retained
methods. Closed generic method bindings and nested synchronous algorithms use
the same transport. General escaping or mutable-variable captures are separate
features.

## Comparison and key semantics

A comparator receives two copied elements and returns int8, int16, int32 or
int64. Negative/zero/positive results select the existing comparison behavior.
There is no extra index argument. The fixed/dynamic emitters retain the
[bounded merge schedule](cpp-array-comparator-sort.md): comparisons consume
indices and never invoke an arbitrary user comparator from `std::sort`.
Stateful or contradictory results therefore remain a finite permutation,
provided each callback returns. A consistent comparison preserves ties. This
bounds the sorting schedule, not callback work or target WCET.

A key callback receives an element and optionally its original int64 index.
It runs exactly once per element, in ascending original-index order. All keys
are cached before sorting. Only cached total-order keys take part in comparisons;
receiver state cannot trigger additional key calls. Equal keys preserve input
order. Integer, boolean, string and supported native enum key rules are
unchanged; floating-point keys remain rejected.

Empty input evaluates its operands and invokes neither callback. A singleton
invokes no comparator but does invoke a key selector once. Both operations
return independent arrays and do not write the original input storage. Explicit
callback side effects retain ordinary method semantics.

## Borrowing and storage

Input evaluation completes into an independent snapshot before acquiring the
final receiver borrows. A completed call such as
`ranker.Values().toSorted(ranker.Compare)` may therefore read or mutate that
same receiver while constructing the input. Immutable environment values are
also staged before the sort. All final receiver names are rechecked for liveness
and compatible aliases; a mutable receiver cannot overlap another receiver in
the same environment or an ordinary enclosing call that retains its borrow.
Readonly methods can borrow readonly storage. Mutable methods require mutable
storage, including when the input happens to be empty.

KIR uses `borrowed-array-toSorted` and `borrowed-array-toSortedBy`, with arguments
`[input, environment…]`, a statically selected target and any closed type
arguments. The target's environment prefix carries NoConsume receiver slots;
the remaining comparator or key parameters and result retain ordinary copy-value
contracts. No owner-bearing public function-pointer ABI is introduced. The
emitter passes small reference wrappers to the existing loops and derives the
optional key-index position from the complete private target signature, including
every environment slot.

The receiver is neither cloned nor reference counted. No heap closure object is
added. Fixed sorts retain their fixed index/key buffers; dynamic sorts retain
their ordinary vector storage. Input/result copies, string keys and user callback
work keep their normal allocation costs. Allocation measurements for scalar
fixed sorts do not establish a general zero-allocation or runtime-speed claim.

Owner/reference-bearing input elements/results, unresolved generic storage and
runtime-selected or escaping borrowed callable values remain outside this
profile. Existing Box-array sorting keeps its separate ownership rules.

See [the common borrowed callback contract](cpp-borrowed-array-callbacks.md)
and [executed verification](verification/borrowed-sort.md).
