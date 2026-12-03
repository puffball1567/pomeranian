# Kenbi: mutually exclusive moves of a wrapped owner

Date: 2026-11-03

A static ownership false positive is reproducible with Kenbi revision
`e20255f436483138d7c331dd54148c3c5341811c`. Both forms below use file-wide
`@kenbi` ownership checking: **four function-name entries checked, zero unchecked**,
with no unsafe vouches. The wrapped owner uses throwing allocation, deleted copy
operations and defaulted moves. Its storage is moved only along the selected
conditional path.

## Reproducer

Save as `conditional.cpp`:

```cpp
// @kenbi
#include <memory>
#include <new>
#include <cstdint>
template<class T> class Owner {
 std::unique_ptr<T> storage;
public:
 explicit Owner(T v): storage(new T(v)) {}
 Owner(const Owner&)=delete;
 Owner& operator=(const Owner&)=delete;
 Owner(Owner&&) noexcept=default;
 Owner& operator=(Owner&&) noexcept=default;
 T read() const {return *storage;}
};
static std::int64_t take(Owner<std::int64_t> p) {auto q=std::move(p);return q.read();}
std::int64_t choose(bool flag) {
 auto p=Owner<std::int64_t>(42);
 auto r=flag ? take(std::move(p)) : take(std::move(p));
 p=Owner<std::int64_t>(7); return r+p.read();
}
```

Run:

```sh
kenbi --format=json conditional.cpp -- -std=c++20
```

Observed: exit 1, `DOUBLE_MOVE`, `double move of 'p->storage'`;
three of four adopted memory flows verify. C++ evaluates exactly one branch
of this conditional. The selected call moves the owner once; its local releases
it after reading. The following assignment initializes a fresh owner before
its next read. The two textual moves are mutually exclusive.

## Structured equivalent

Replace the conditional initializer with:

```cpp
auto r = [&]() -> std::int64_t {
  if (flag) {
    return take(std::move(p));
  } else {
    return take(std::move(p));
  }
}();
```

Observed with the same checker/options: exit 0, zero findings, four of four
adopted memory flows verified, four function-name entries checked and zero
unchecked. No verification override or configuration change is needed.

The minimal reproducer is a static-only check. The rejected form is not compiled
or executed by the feature tests. Hakuryu emits structured conditional value
selection for Box operand trees so the checker can inspect the exclusive paths.
This remains ordinary compiler-generated borrowing/movement with the same
source semantics. Executed generated-code and compiler-memory evidence is
recorded in [the lazy-owner feature report](lazy-owners.md).

## Intermediate owning-record field moves

A separate isolated generated-KIR case with two Box fields also exposes an
origin-tracking false positive on the same checker revision/configuration.
The source shape is:

```ts
type Resource = { owner: Box<int64>, extra: Box<int64>, tag: int64, label: string }
function pack(flag: boolean, left: Box<int64>, right: Box<int64>): Resource {
  return flag
    ? { owner: left, extra: right, tag: 0, label: "packed\0" }
    : { owner: right, extra: left, tag: 0, label: "packed\0" }
}
```

The generated case includes a caller constructing both owners and reading the
returned record. Each selected branch originally staged existing fields by
value, then moved those independent temporaries into the final aggregate:

```cpp
Owner field0 = std::move(left);
Owner field1 = std::move(right);
// Scalar/string snapshots follow in source order.
return Resource{std::move(field1), std::move(label), std::move(field0), tag};
```

These are distinct owner objects. Moving an original into its temporary and
then moving that temporary into its final field is valid C++ ownership transfer.
The opposite branch swaps the original owners; only one branch executes.
Observed on the isolated generated input: exit 1, two `DOUBLE_MOVE` errors on
the original owners, two `UNKNOWN_VAR` advisories on the field temporaries,
four of six adopted flows verified. File-wide ownership checks cover **35
function-name entries, zero unchecked**, with zero unsafe vouches.

The current builder retains direct references to existing owner variables until
final field initialization:

```cpp
auto& field0 = left;
auto& field1 = right;
// The same scalar/string snapshots follow in the same source order.
return Resource{std::move(field1), std::move(label), std::move(field0), tag};
```

Observed on the equivalent generated input with the same checker/options:
exit 0, zero findings, six of six adopted flows verified, the same 35 names
checked and zero unchecked/unsafe vouches. This also removes an intermediate
move per existing owner field. KIR alias validation prohibits later field
operands from observing or changing those owners; the final record stores
values and contains none of these compiler-local references.

The rejected generated input is a static-only probe and is not compiled or
executed. Production code uses the direct destination transfer and passes the
ordinary gates; its native comparisons and memory checks are recorded in
[the owner-selection report](owner-selection.md). These observations identify
a field-origin tracking limitation; the checker implementation's precise root
cause is not established by this report.
