# Fixed-array rest bindings

For constructing larger fixed arrays, see [concatenation](cpp-array-concat.md).

Array patterns can collect their remaining elements into a named fixed-array
value with `...name`:

```ts
function sum([head, ...tail]: [3]int64): int64 {
  return head + tail[0] + tail[1];
}
function result(): int64 {
  let [head, ...tail] = [1, 2, 3];
  [head, ...tail] = [tail[1], head, tail[0]];
  return sum([head, tail[0], tail[1]]);
}
```

This works in `let`/`const` declarations, assignment, nested array/record patterns,
typed named/arrow parameters and fixed-array `for-of` value patterns. A rest
binding must be last and have no trailing comma. Declarations, parameters and
iteration bindings require a simple name; reassignment may use a checked
variable-rooted field/index path, for example `[head, ...box.tail] = values`.
The rest target must have the exact derived fixed-array type. It is not
a variadic parameter, spread argument, dynamic slice or object-rest operation.
Record patterns have their own [structural rest support](cpp-record-rest.md).
An `.entries()` loop still requires the outer `[index, value-pattern]` pair;
rest is allowed inside its value pattern, not instead of that pair.

For a source of `[N]T` with `K` preceding positions (including holes), the result
is `[N-K]T`. `K > N` is rejected. Empty remainders preserve the element type,
including arrays, records and callback signatures. An entirely empty literal
still needs context: `const [...values]: [0]int64 = [];` is valid.

The source expression is evaluated once into an immutable value snapshot before
any target assignment. Each source element expression is evaluated even if a
pattern ignores that element. Subsequent writes to a rest array do not change
the source. `const` retains the language's existing deep read-only behavior.
Existing assignment shape/type checks and duplicate-binding checks apply.

The frontend lowers rest into existing KIR fixed-array construction and indexed
reads. Generated C++ uses `std::array`; no dynamic allocator or manual release
is added. Value-copy costs and target stack budgets remain relevant, particularly
for large nested arrays. Existing array extent, rank and storage limits apply.
