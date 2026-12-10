# Tagged scalar unions

`Union<A, B>` is a high-level discriminated value that stores one of two
fixed-width integers or booleans. Construction specifies both member types.
A type alias can name the pair.

```ts
type Reading = Union<int16, uint64>;

function readError(hasError: boolean): int16 {
  const reading: Reading = hasError
    ? unionFirst<int16, uint64>(-1)
    : unionSecond<int16, uint64>(42);
  const error = unionReadFirst(reading);
  return error.ok ? error.value : 0;
}
```

`unionIsFirst` tests which member is active. `unionReadFirst` and
`unionReadSecond` return `{ok, value}` with the selected member's type. For an
inactive member they return `ok: false` and zero or `false` without reading
that member. Check `ok` to distinguish an inactive member from a stored zero
or `false`.

The C++ backend emits a discriminator and an inline C++ `union`. Copying a
union value copies its discriminator and active member. Assigning a newly
constructed value can select the other member. Koichiro checks the generated
projections, including a checker-only copy in which each tag guard is removed.
The compiler requires a type-confusion diagnostic at every unguarded read
before accepting the guarded implementation.
[C++ copy-assignment rules](https://eel.is/c++draft/class.copy.assign)

The union uses automatic value storage. In the freestanding profile, the tag
and member storage count as two slots under `-freestanding-max-record-fields`.
For example, build the [union example](../examples/freestanding-unions/main.pome)
with a checker configured for `pomec`.

```sh
pomec build -c -freestanding -freestanding-max-record-fields 2 \
  -o reading.o examples/freestanding-unions/main.pome
```

The supported tagged representation covers trivial scalar members. Use
native unions for direct C++ member syntax and tag-free storage.
[Native unions](cpp-native-unions.md)
[Verification record](verification/tagged-unions.md)
