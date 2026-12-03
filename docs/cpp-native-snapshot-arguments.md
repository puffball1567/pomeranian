# Native scalar and fixed-array rvalue arguments

Native C++ imports can pass independent scalar, enum and fixed-array snapshots
to exact `T&&` and `const T&&` parameters. This applies to native constructors,
instance methods, static factories and free functions with native owner
arguments. [Ordinary ownerless functions](cpp-native-free-values.md) now support
the same bounded rvalue snapshots under their own reviewed contracts.

```ts
import cpp { CreateMove, ArrayU64Move, ArrayU64Const } from "snapshots";

function result(): int64 {
  const input: [3]uint64 = [7, 11, 13];
  let value = CreateMove(input);
  const first = ArrayU64Move(value, input);
  const second = ArrayU64Const(value, input);
  assert(input == first);
  assert(input == second);
  return 42;
}
```

The native mutable-rvalue overload may overwrite its argument. It receives a
wrapper-local snapshot, so the source `input` remains usable and unchanged.
This differs from native owner `T&&` arguments, which consume a source owner.
No reference variable, writeback or lifetime annotation is added to the source.

## Explicit parameter modes

| Native parameter | Catalog `parameterPassing` | Native argument expression |
| --- | --- | --- |
| `T` | `value` | The independent snapshot |
| `const T&` | `const-ref` | Explicit const lvalue reference to the snapshot |
| `T&&` | `rvalue-ref` | `std::move(snapshot)` |
| `const T&&` | `const-rvalue-ref` | Explicit const rvalue reference to the snapshot |

`T` is bool, a fixed-width integer, IEEE binary32/binary64, a nominal native
enum or an admitted `std::array` shape. The existing [array limits](cpp-native-value-arrays.md)
remain: at most eight dimensions and 4096 scalar/enum/string leaf slots; empty
extents do not erase the budget. Scalar strings use their own [explicit input modes](cpp-native-strings.md).
[Fixed arrays of owning strings](cpp-native-string-arrays.md) also use independent
snapshots, including nested and empty shapes; their byte allocation is not
bounded by the shape budget. Records, resource owners, dynamic containers and
pointer/reference leaves remain outside this profile. Mutable lvalue and
volatile references remain unsupported.

Discovery retains alias declaration scope and const/reference aliases. Explicit
signature selections distinguish overloads with identical source types. Exact
native method/function pointers preserve the selected reference category.
Constructor traits use the actual argument type/category and require
nonthrowing construction. Neither a const rvalue cast nor a binding selection
makes a throwing native operation nonthrowing.

Native calls require reviewed trusted, nonthrowing, nonescaping contracts.
Callees must not retain snapshot addresses beyond the call. A native result
reference or view still needs its independent explicit result projection and
must remain valid until copied. Floating values undergo no added arithmetic
or NaN normalization; arbitrary external computations retain their own behavior.

See the [runnable CLI example](../examples/native-snapshot-arguments/main.kirsrc),
[native API](../examples/native-snapshot-arguments/api.hpp),
[selection plan](../examples/native-snapshot-arguments/selections.json) and
[verification record](verification/native-snapshot-arguments.md).
