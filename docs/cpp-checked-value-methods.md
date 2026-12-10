# Checked collection value methods

Pomeranian offers direct methods for Map access and checked array editing. These
spellings lower to existing KIR operations with automatic ownership and cleanup.
They add no runtime method table or manual lifetime management.

For string splitting/trimming and string-array joining, see
[text value methods](cpp-text-value-methods.md).
For read-only length/size properties, negative-index `.at` and checked byte
access, see [sequence access](cpp-sequence-access.md).

## Map methods

| Method | Result and behavior |
| --- | --- |
| `get(key)` | `{ok, value}`; a missing key returns `ok: false` and the value type's zero value. |
| `getOr(key, fallback)` | The stored value when the key exists, or the supplied fallback when it is missing. |
| `has(key)` | Boolean membership. |
| `set(key, value)` | An independent Map containing the replacement or inserted entry. |
| `insertIfAbsent(key, value)` | `{ok, value: Map}`. `ok` is true when the key was inserted. |
| `replace(key, value)` | `{ok, value: Map}`. `ok` is true when an existing key was replaced. |
| `exchange(key, value)` | `{ok, previous, value: Map}`. Always stores the new value. `ok` reports whether a previous entry existed. |
| `delete(key)` | An independent Map without that key; an absent key leaves the contents unchanged. |
| `take(key)` | `{ok, value, rest}`; returns the removed value and an independent Map without that key. |
| `clear()` | An empty Map of the same type. The receiver is evaluated once. |
| `pick(keys)` | An independent Map containing the entries whose keys appear in the array. |
| `omit(keys)` | An independent Map excluding the entries whose keys appear in the array. |
| `filter(predicate)` | An independent Map containing the entries that satisfy the predicate. |
| `partition(predicate)` | `{accepted, rejected}` with independent Maps for the matching and remaining entries. |
| `merge(other)` | An independent Map; `other` wins when keys overlap. |
| `keys()` | An owning array of keys. |
| `values()` | An owning array of values. |
| `entries()` | An owning array of `{key, value}` records. |
| `pairs()` | An owning `Array<[K,V]>` snapshot for positional destructuring and reconstruction. |

Updates return independent Maps and preserve the receiver.
Keep the returned Map to retain an update. This differs from JavaScript Map's
mutation API. Keys use the existing fixed-width integer, boolean and byte-string
families; floating keys are rejected. Values retain the existing supported Map
payload restrictions.

`table = table.take(key).rest` and `values = values.pop().rest` can reuse the
destination's storage when the remaining operands cannot observe the old
receiver or invoke effectful code. `shift` and `removeAt` use the same
assignment rule. Other destinations retain independent value semantics.
See [checked assignment verification](verification/checked-self-edits.md).

`insertIfAbsent` preserves a present value, including empty, zero and null
values. `replace` preserves the Map on a miss. `exchange` returns a previous
value of the Map's value type and uses its ordinary zero value on a miss.
Its `value` field always contains the updated Map. All three evaluate the
receiver, key and value once in that order. Keep the returned Map to apply the
edit. The free forms are `mapInsertIfAbsent`, `mapReplace` and `mapExchange`.
[Checked Map write verification](verification/map-checked-write.md)

`getOr` (also available as `mapGetOr(table, key, fallback)`) requires a
fallback of the Map's value type. A present key with a zero, empty or null
value still returns its stored value. Receiver, key and fallback expressions
each evaluate once, in that order, including when the key exists. The returned
value has independent value semantics. See [the fallback verification](verification/collection-fallback.md).

`take` returns `ok: false`, the value type's zero value and a copy of the
receiver on a miss. A present zero or empty payload returns `ok: true`.
For example, `const {ok, value, rest} = settings.take("port")` keeps the
original settings available while exposing the removed value and remaining
entries separately. The key has the Map's exact key type and evaluates
after the receiver. `clear` returns an empty Map without copying the
receiver's entries. The free forms are `mapTake(table, key)` and
`mapClear(table)`. See [Map editing verification](verification/map-edit.md).

`pick` and `omit` accept fixed arrays and `Array<K>`. Key literals use the
Map's declared key type. A duplicate contributes at most one entry, and
missing keys are ignored. An empty key list gives an empty result for `pick`
and a copy of the receiver for `omit`. Receiver and key expressions each
evaluate once, in that order.

```ts
const settings = new Map<string, int64>().set("port", 42).set("workers", 4)
const network = settings.pick(["port"])
const worker = settings.omit(["port"])
```

The free forms are `mapPick(table, keys)` and `mapOmit(table, keys)`.
Lookup and removal use the Map's existing key equality. See
[selection verification](verification/map-selection.md).

Use `filter` and `partition` to select entries by value or key. The callback
accepts `(value)` or `(value, key)` with the Map's exact types and returns
`boolean`. Both operations evaluate the receiver and callback once, in that
order, then invoke the callback once per entry. Map traversal order is
unspecified. A callback needs a non-null proof or an explicit fallback even
when the Map is empty. Immediate arrows may capture immutable copyable values.

```ts
const limits = new Map<string, int64>().set("soft", 12).set("hard", 42)
const high = limits.filter(value => value >= 20)
const {accepted, rejected} = limits.partition(
  (value, key) => key === "hard" && value > 0
)
```

The Map supplies the arrow's value type, optional key type and `boolean`
result context. A named generic predicate can infer type arguments from the
same value and key types. Explicit type arguments can fix a leading prefix.
The usual generic constraints and declared defaults apply.

The free forms are `mapFilter(table, predicate)` and
`mapPartition(table, predicate)`. See [Map predicate verification](verification/map-predicates.md)
and [callback inference verification](verification/map-callback-context.md).

```ts
function result(): int64 {
  const original = new Map<string, int64>()
  const updated = original.set("answer", 42)
  let total: int64 = 0
  for (const {key, value} of updated.entries()) {
    total += value
  }
  return original.has("answer") ? 0 : total
}
```

`for (const entry of table.entries())` also accepts the entry records. Map
iteration and snapshot order are unspecified; entry associations are preserved.
Use `for (const [key,value] of table)` or iterate a saved `table.pairs()`
snapshot for positional destructuring. [Map pairs](cpp-map-pairs.md)
An entry snapshot is an ordinary owning array and can itself use Array's
indexed `entries()` iteration: `for (const [index, entry] of rows.entries())`.
Saved snapshots remain independent of subsequent returned updates, including
supported nested owning arrays and byte strings.

## Array methods

| Method | Receivers | Result and behavior |
| --- | --- | --- |
| `read(index)` | Fixed arrays and owning `Array<T>` | `{ok, value}`; out of range returns a zero value. |
| `write(index, value)` | Fixed arrays and owning `Array<T>` | `{ok, value: array}`; out of range returns unchanged contents. |
| `append(value, ...)` | Owning `Array<T>` | An independent array with one or more appended values. |
| `insertAt(index, item, ...)` | Owning `Array<T>` | Checked `{ok, value: array}` with one to 64 items inserted before the given position. |
| `insertAllAt(index, items)` | Owning `Array<T>` | Checked `{ok, value: array}` with a fixed array or `Array<T>` inserted in order. |
| `pop()` | Owning `Array<T>` | `{ok, value, rest}` from the last element. |
| `shift()` | Owning `Array<T>` | `{ok, value, rest}` from the first element. |
| `removeAt(index)` | Owning `Array<T>` | `{ok, value, rest}` from the selected position. |
| `extractRange(start, count)` | Owning `Array<T>` | `{ok, value, rest}` with the removed span in `value` and the remaining array in `rest`. |
| `eraseRange(start, count)` | Owning `Array<T>` | `{ok, value}` with the remaining array in `value`. |
| `replaceRange(start, count, items)` | Owning `Array<T>` | `{ok, value}` with the replacement applied. |
| `exchangeRange(start, count, items)` | Owning `Array<T>` | `{ok, value, rest}` with the removed span in `value` and the updated array in `rest`. |
| `chunks(width)` | Fixed arrays and owning `Array<T>` | `{ok, value: Array<Array<T>>}` with consecutive groups, including a short final group. |
| `windows(width, step?)` | Fixed arrays and owning `Array<T>` | `{ok, value: Array<Array<T>>}` with full-width windows starting at multiples of `step`. |

All editing operations preserve the receiver. On an empty receiver or invalid
index, `pop`, `shift` and `removeAt` return `ok: false`, a zero element and
unchanged `rest`. Indices accept the existing signed and unsigned fixed-width
integer types. Checked failures return ordinary values.

Insertion accepts positions from zero through the length, inclusive.
Position zero can insert into an empty array, and the length appends.
An invalid position or a result larger than the native container's maximum
returns `ok: false` with the original contents. Items evaluate in order
after the receiver and index, including on a miss. The existing hosted
allocation policy applies. The free form is `arrayInsertAt(values, index, item, ...)`.
See [insertion verification](verification/checked-array-insert.md).

`insertAllAt` uses the same position rules and accepts a whole segment of
the exact element type. An empty segment at a valid position succeeds and
preserves the contents. Both inputs retain independent value semantics,
including an insertion such as `values.insertAllAt(0, values)`. Use
`arrayInsertAllAt(values, index, items)` for the free form.
See [segment verification](verification/checked-array-insert-all.md).

Range removal uses a zero-based start and an element count. Each may use a
different signed or unsigned fixed-width integer type. A valid start is
between zero and the length, and a valid count is between zero and the number
of elements after that start. A zero count succeeds, including at the end or
on an empty array. Invalid ranges return `ok: false` with the original contents
and, for `extractRange`, an empty removed array. Both methods preserve element
order. Use `eraseRange` when only the remainder is needed. The free forms are
`arrayExtractRange(values, start, count)` and `arrayEraseRange(values, start, count)`.
See [range removal verification](verification/checked-array-remove-range.md).

`replaceRange` and `exchangeRange` use the same strict range and accept a fixed
array or `Array<T>` of the exact same element type as the receiver. A count
of zero inserts before `start`. Empty replacement items remove the selected
elements. If the range is invalid or the resulting length exceeds the native
container limit, `ok` is false, the array retains its original contents, and
`exchangeRange` returns an empty removed span. All four operands evaluate once
in order on both success and failure. The free forms are
`arrayReplaceRange(values, start, count, items)` and
`arrayExchangeRange(values, start, count, items)`.
See [range replacement verification](verification/checked-array-replace-range.md).

```ts
const words: Array<string> = ["one", "old", "three"]
const changed = words.exchangeRange(1, 1, ["two", "two and a half"])
// changed.value is ["old"], and changed.rest has the new four elements.
```

```ts
function result(): int64 {
  const values: Array<int64> = [40]
  const last = values.append(2).pop()
  return last.ok ? last.value + last.rest.read(0).value : 0
}
```

The [combined runnable example](../examples/checked-value-methods.kirsrc)
returns 42. Literal-key selectors such as `values["read"](index)` retain the
same checking as dot syntax.

## Chunking and sliding windows

Widths and steps use positive fixed-width integers. `windows` defaults to a
step of one and starts at index zero. For `[1, 2, 3, 4, 5]`, `chunks(2)`
returns `[[1, 2], [3, 4], [5]]`, and `windows(3, 2)` returns
`[[1, 2, 3], [3, 4, 5]]` in `value`.

With positive sizes, an empty input succeeds with no rows. A width greater
than the input gives one chunk of the entire nonempty input or an empty window
result. A zero or
negative width or step returns `ok: false` and an empty result. A result with
more rows than the native container can hold also returns `ok: false`.

Rows own their elements independently, including elements shared by the
positions of overlapping windows. The receiver, width and step each run
once in source order. The free forms are `arrayChunks(values, width)` and
`arrayWindows(values, width, step?)`.
[Chunk and window verification](verification/array-segments.md)

## Lookup and boundaries

The [collection method lookup rules](cpp-collection-methods.md#lookup-and-evaluation)
also apply here. Receivers are evaluated once before arguments, from left to
right. Declared extensions and class field/getter precedence remain intact;
ordinary local names do not replace builtin properties. Private extensions in
another module do not intercept a builtin call.

Builtin method references, optional builtin calls and explicit builtin method
type arguments remain rejected. Nullable function values *stored inside* a Map
retain their existing checked optional-call behavior. Each underlying operation
keeps its payload, generic, allocation and capability restrictions. This API
does not imply unrestricted C++ member discovery, JS dynamic semantics or npm
compatibility.

These methods expand usable scopes in existing partial goals. Method counts
are source mappings, not percentages of all C++/TS APIs or overall completion.
See [the progress checklist](cpp-source-progress.md) and
[executed verification results](koichiro-compiler-verification.md).
