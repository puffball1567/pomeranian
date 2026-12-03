# Integer-constrained generic Map keys

Hosted `Map<K,V>` functions may use an integer-constrained key parameter:

```ts
function put<K extends integer, V extends comparable>(
  table: Map<K,V>, key: K, value: V
): Map<K,V> {
  return mapSet(table,key,value)
}

function keys<K extends integer, V extends comparable>(
  table: Map<K,V>
): Array<K> {
  return toSorted(mapKeys(table))
}
```

`integer`, `signedInteger` and `unsignedInteger` provide the key proof. Inference,
explicit arguments, typed generic function references and defaults substitute
both the key and value. Nested Maps, owning arrays, records and callback types
retain their existing copy-value requirements. Fixed and dynamic default sorting
also accept integer-constrained elements, using the enclosing function's proof.

`comparable`, `ordered`, `number`, `floating` and unbounded parameters do not
prove an integer key. Such declarations are rejected even when unused or empty.
Concrete boolean, string and scoped native enum keys remain supported; those
types cannot instantiate an integer-constrained parameter. There is no implicit
conversion between integer widths or signedness.

Operations preserve the existing independent value semantics: updates return
new values, lookups do not insert, missing values are default-initialized, bulk
length mismatches return an empty table with `ok:false`, and the final duplicate
key wins. Iteration has no ordering promise; sorted key snapshots use the
instantiated integer's signedness. Deleting from the original variable while
iterating retains the original snapshot.

C++ instantiates concrete `std::unordered_map<K,V>` specializations. This adds
no runtime type descriptor, boxed key, reference counter or allocator policy.
Automatic RAII ownership remains in force. Maps remain hosted; this extension
does not expose containers or generic functions through a public C/C++ ABI.

The [executable example](../examples/integer-map-generics.kirsrc) returns 42
through the source CLI. The test corpus is split into reusable operation modules, reexports
and eight concrete callers. See the [verification report](verification/integer-map-generics.md)
for handwritten Go comparisons, memory checks and the progress denominator.
