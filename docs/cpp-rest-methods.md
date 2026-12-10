# Rest parameters on source methods

Static and read-only instance methods can collect homogeneous trailing values
into an owning `Array<T>` parameter. Direct calls accept empty packs, multiple
values, and mixed dynamic-array spreads. Ordinary generic inference, explicit
and partial type lists, declared type defaults and trailing fixed defaults
apply.

```ts
class Totals {
  bias: int64
  sum(head: int64 = this.bias, ...values: Array<int64>): int64 {
    let total = head
    for (const value of values) { total += value }
    return total
  }
  static collect<T>(head: T, ...values: Array<T>): Array<T> {
    return [head, ...values]
  }
}

function result(): int64 {
  const totals = new Totals(30)
  const values: Array<int64> = [5, 7]
  return totals.sum(30, ...values)
}
```

The [runnable example](../examples/rest-methods.kirsrc) returns 42 and also
checks the omitted receiver-dependent default and a generic static call.

## Evaluation and defaults

The receiver is evaluated once before supplied arguments. Values and spread
sources run once in source order. Existing default adapters initialize omitted
fixed suffixes afterward, then supply an empty rest array. Defaults can use
earlier arguments or the instance receiver. A spread cannot supply a required
or defaulted fixed argument; provide that argument before starting the rest
segments.

Rest packing and returned arrays retain independent owning value semantics.
Mutating a returned copy does not change its input or another saved value.
Strings and arrays retain normal allocation/copy costs and automatic cleanup.
An immutable capturing arrow may invoke a direct rest method using its normal
saved values. This does not make the rest method an escaping callable.

## Overloads and references

Nongeneric method groups can mix fixed and rest declarations. Selection uses
exact argument types, accepted arity and spread positions, without C++ implicit
conversions or a preference for fixed declarations. Ambiguity is an error.
For example, `choose(values: Array<uint64>)` and
`choose(...values: Array<uint64>)` are distinct: `choose(values)` selects the
fixed form; `choose(...values)` selects the rest form.

A complete function annotation can select a fixed candidate from such a group.
Rest candidates are skipped in annotated function-value selection. A single
instance or extension rest method can be saved in an inferred const binding;
see [saved rest methods](cpp-saved-rest-methods.md). Direct and saved `?.()`
calls discard their results with ordinary automatic cleanup.
Generic overload groups retain their existing restriction.

## Limits and representation

Rest must be the final parameter and cannot have a default. The existing
64-parameter declaration limit and 64-rest-segment call limit still apply; an
instance receiver is a fixed parameter, not a rest segment. Supported copyable
element types and type constraints follow ordinary rest calls. Getters cannot
declare rest parameters. [Scope-bound local rest arrows](cpp-local-rest.md)
retain their capture and escape checks.
[Module-level rest arrows](cpp-rest-arrows.md) use ordinary rest packing.
[Explicit constructors and nongeneric extension methods](cpp-rest-construction.md) also support direct rest calls.

Calls lower to existing default adapters, owned-array packing and ordinary KIR
calls with fixed parameter counts. No C/C++ ellipsis, native variadic ABI,
runtime overload dictionary, new KIR opcode or manual memory operation is
introduced. Rest allocation does not enable the nonallocating freestanding
profile. Instance receivers remain read-only values.

Go comparisons, rejection/limit checks and native memory results are recorded
in [compiler verification](koichiro-compiler-verification.md).

[Direct optional source calls](cpp-optional-source-calls.md) also support method
and known rest invocations while preserving void optional-call semantics.

[Saved rest methods](cpp-saved-rest-methods.md) support inferred const bindings,
immutable aliases and local ordinary/optional calls without exposing general
rest function pointers.

[Saved static rest functions](cpp-saved-rest-functions.md) also support inferred
const bindings, aliases, generic specialization and local optional calls.
