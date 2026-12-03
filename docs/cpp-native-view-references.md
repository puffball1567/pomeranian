# Native string-view references

C++ `std::string_view` reference results can be copied to owning Pomeranian strings.
The adapter first copies the view descriptor, then copies its exact byte range
while backing storage is still live. Neither a native reference nor a persistent
view is exposed to source code.

```ts
import cpp { CreateBorrow, Rvalue, Write, FreeTake, EchoMove } from "views";

function result(): int64 {
  const input = "answer";
  let value = CreateBorrow(input);
  const saved = Rvalue(value);
  Write(value, "changed");
  const changed = FreeTake(value);
  assert(saved == input);
  assert(changed == "changed");
  assert(EchoMove(input) == input);
  return 42;
}
```

## Explicit result categories

All four reference modes require `resultLifetime: "until-copy"` and source
result type `string`. By-value views retain their existing mode.

| Native result | `resultPassing` |
| --- | --- |
| `std::string_view` | `string-view-copy` |
| `std::string_view&` | `string-view-ref-copy` |
| `const std::string_view&` | `string-view-const-ref-copy` |
| `std::string_view&&` | `string-view-rvalue-ref-copy` |
| `const std::string_view&&` | `string-view-const-rvalue-ref-copy` |

Methods, consuming receivers, native-owner free functions, ordinary free/static
calls and independently live global/static results share the copy behavior.
Receiver/argument consumption remains independent of the result's reference
category. Empty default views produce an empty string without reading a possibly
null data pointer. Embedded NUL and arbitrary bytes preserve length and content.

## View input categories

Owning source strings can supply `std::string_view`, `const std::string_view&`,
`std::string_view&&` and `const std::string_view&&` through explicit
`string-view`, `string-view-const-ref`, `string-view-rvalue-ref` and
`string-view-const-rvalue-ref` modes. The transient view points into an independent
owning wrapper snapshot. Native descriptor mutation cannot change source bytes.
Borrowed inputs require the reviewed `noEscape` promise.

Const-reference inputs explicitly cast the temporary descriptor to
`const std::string_view&`. Constructor traits use that exact category, preventing
an available rvalue constructor from silently winning overload resolution.
Mutable/const rvalue inputs similarly retain their exact native category.
Member/function pointers independently validate native signatures.

For a function returning a reference to its temporary view argument, descriptor
copying must finish in the same full expression as the call. The descriptor is
then independent, and its bytes are copied before the owning string snapshot
is destroyed. A result already dangling inside the native callee cannot be
repaired; until-copy validity remains an external contract.

Discovery retains target canonical string-view identity, scoped aliases,
constness and reference kind. Generic string reference-copy modes do not select
view references. Wide/custom-traits views, volatile views, mutable lvalue view
inputs and missing/wrong projection modes remain unsupported by this profile.

The actual standard-library assignment workload uses globally backed native
view descriptors only while their backing string remains unchanged. All native
descriptor owners leave scope before that backing storage is cleared. This is a
reviewed precondition, not general verification of arbitrary library lifetimes.

No source reference/view variable, allocator, refcount or manual release API is
added. See the [API](../examples/native-view-references/api.hpp),
[selection plan](../examples/native-view-references/selections.json),
[CLI source](../examples/native-view-references/main.kirsrc) and
[verification](verification/native-view-references.md).
