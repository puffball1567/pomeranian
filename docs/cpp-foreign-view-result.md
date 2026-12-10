# Copying borrowed native string results

A binding can accept an exact `std::string_view` native result and immediately
copy its bytes into an owning source string. Both fields are required:

```json
{
  "resultPassing": "string-view-copy",
  "resultLifetime": "until-copy"
}
```

The source result type must be `string`. The existing nonthrowing declaration,
effects and explicit trusted reason are still required. Ordinary
`string-value` results continue to require exact `std::string` return types;
no implicit result conversion or overload relaxation is introduced.

## Lifetime contract

`until-copy` promises that the complete returned byte range remains readable
and is not concurrently modified until the generated wrapper finishes copying.
This promise is trusted, not inferred or Koichiro-verified. The mode does not repair
a dangling view. A view into a native local or a destroyed by-value parameter
violates the contract and is not made safe by immediate copying.

Views into wrapper-owned string snapshots passed as views or const references
can be copied before those snapshots are destroyed. Static storage can also
qualify. Shared mutable library storage requires an external synchronization
guarantee covering the copy, not merely the native call. If such a guarantee
cannot be made, do not register this contract.

Parameter `noEscape` continues to forbid retention by the library. This result
contract separately permits a view back into borrowed input for immediate
wrapper consumption; no borrowed view escapes into source code.

## Generated behavior

The wrapper invokes the native function once, stores its returned view, then
copies `data()` and `size()` before destroying wrapper arguments. Embedded
NUL and high bytes are preserved. An empty view returns an empty owning string
without passing a potentially null data pointer to a string constructor.

Subsequent source changes are independent of the native storage and original
input. Users do not release the view or copied string manually. Copying can
allocate and is not zero-copy or bounded-time; the native `noThrow` promise
does not promise allocation-free wrapper execution. Hosted memory is required.

Raw pointer, reference, span, resource and arbitrary aggregate results are not
accepted by this mode. Result lifetime fields on other modes are rejected.
Tests cover contracts and serialization, exact signature rejection, default
empty views, temporary input owners, NUL/high bytes, independent copies and
single native calls under sanitizer/Valgrind configurations.
