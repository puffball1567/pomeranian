# Type inference for borrowed method callbacks

A direct owning class method can be passed to a synchronous array algorithm
without spelling out its closed type arguments:

```ts
class Mapper {
  visits: Box<int64>;
  Identity<T>(value: T): T {
    boxWrite(this.visits, boxRead(this.visits) + 1);
    return value;
  }
  Sum<T extends integer>(total: T, value: T): T {
    boxWrite(this.visits, boxRead(this.visits) + 1);
    return total + value;
  }
}
let mapper = new Mapper(box(0));
const values: [2]uint8 = [20, 22];
const copied = values.map(mapper.Identity); // T = uint8
const total = copied.reduce(mapper.Sum, 0); // T = uint8; contextual seed
```

The [complete example](../examples/borrowed-inference.kirsrc) returns `42`.
The receiver is borrowed with its original identity. Repeated callback calls
observe the same object, and its storage is released automatically at scope
exit. Mutable methods require mutable storage, including for empty input.

## Selection rules

The common [array inference](cpp-array-callback-inference.md) pass combines
receiver evidence, input element types, an optional `int64` callback index and
the reduction seed. Comparator operands both supply the element type. A known
accumulator type supplies context for a literal seed; seed evaluation still
occurs once in its original runtime position.

Without an explicit selection, operand evidence takes precedence over fallback
defaults. For example, `Copy<T = uint8>(v: T): T` receives `T = string` from
`Array<string>`. A required explicit prefix such as `Keep<P,T>` used as
`host.Keep<int8>` fixes `P` while inferring `T` from the element. An explicit
prefix that already resolves every remaining default freezes that selection;
it cannot be changed to fit an incompatible array element. Defaults may refer
to an earlier selected parameter. Result-only parameters require a declared
default or explicit argument. All constraints remain mandatory.

The inference connects twenty borrowed algorithm families:
`map`, `filter`, `flatMap`, `reduce`, `reduceRight`, `every`, `some`, `findIndex`,
`findLastIndex`, `countIf`, `forEach`, `find`, `findLast`, `findOr`, `findLastOr`,
`toSorted`, `toSortedBy`, `partition`, `groupBy` and `distinctBy`. Each retains its element, result and
callback-signature restrictions. This is not an expansion of owner-bearing
element or result support.

## Transport and lifetime

The frontend selects the method and appends its stable receiver, completes the
common type inference, then constructs the private borrowed callback descriptor.
All inferred and defaulted arguments reach KIR as closed types. Copy-value
methods and free functions use the same type-selection pass. The private
descriptor is constructed only after selection; it cannot discard a remaining
defaulted argument.

The existing [borrowed callback contract](cpp-borrowed-array-callbacks.md) and
[sorting contract](cpp-borrowed-sort.md) remain in effect. Input snapshots and
seed/environment evaluation complete before the final receiver borrows are
checked. Readonly aliases are allowed; overlapping mutable borrows and consumed
receivers are rejected. Sorting keeps its bounded merge schedule and cached
keys. No new KIR field, owner-bearing public function value, heap closure,
receiver clone or reference count is introduced.

This profile requires closed copy-value callback operands/results. It does not
infer a symbolic caller's unresolved type parameter or infer an uninstantiated
saved method value from later uses. Direct
[generic method overload groups](cpp-method-overload-inference.md) additionally
support exact operand-based selection in immediate array callback positions. Saved
closed method values and local arrows keep their existing separate rules.
Allocation behavior comes from input/result values and user code; inference
itself adds no runtime operation.

See [executed verification](verification/borrowed-callback-inference.md).
