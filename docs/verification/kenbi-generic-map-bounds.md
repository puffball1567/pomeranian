# Kenbi generic bulk Map bounds diagnostic

Date: 2026-11-08–09.

The source-current checker reports two `UNVALIDATED_INDEX` findings for this
valid dependent-type loop. Clang accepts the translation unit in semantic-only
mode. The example is inspected statically; it is never executed.

```cpp
#include <cstddef>
#include <type_traits>
#include <vector>
#include <unordered_map>
template<class K,class V> requires (std::is_integral_v<K> && std::is_integral_v<V>)
std::unordered_map<K,V> build(const std::vector<K>& keys,
                             const std::vector<V>& values) {
  std::unordered_map<K,V> out;
  if (keys.size() != values.size()) return out;
  for (std::size_t i=0; i<keys.size(); ++i)
    out.insert_or_assign(keys[i],values[i]);
  return out;
}
// @kenbi
// @spatial
// @initcheck
```

```sh
clang++ -std=c++20 -fsyntax-only bulk-bounds.cpp
kenbi --format=json bulk-bounds.cpp -- -std=c++20
```

Expected: no bounds error. Actual: exit 1 with two findings stating that `i`
is bounded but the checker cannot see the buffer size. The generated lambda
form reports that no bound check is present. All three mandatory axes report
`mode=file`, with one checked function in the reduction, no unchecked functions
and no unsafe vouches. This is a bounds-analysis false positive, not missing
scope configuration: `i` is unsigned, the loop proves `i < keys.size()`, the
preceding branch proves equal vector sizes, and neither const vector is
modified before the accesses. Integral template constraints rule out user-defined
copy constructors or hash operations that might change the input vectors.

Bulk Map emission now checks equal lengths and walks keys with a range loop
and values with a paired const iterator. The value iterator is dereferenced
exactly once per key and reaches the end only after the final insertion; empty
inputs perform no dereference. This retains one insertion pass, no new
allocation and the same duplicate/mismatch semantics, including vector boolean
proxies. No iterator or proxy escapes into the result. The standalone
replacement passes the same mandatory static axes without findings or unsafe
vouches. It does not add a runtime check or change the checker configuration.

The checker source inventory and native differential/sanitizer evidence are
recorded in [integer Map generic verification](integer-map-generics.md).
The checker project was not modified.
