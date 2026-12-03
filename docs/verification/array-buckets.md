# Ordered partition and grouping

`partition` returns owning `accepted` and `rejected` arrays. `groupBy`
returns an owning `Map<K, Array<T>>`. Both classify each value once in
input order and preserve order within each output group. They accept
fixed or owning arrays and a typed callback with an optional original
`int64` index. [Collection method contracts](../cpp-collection-methods.md#grouping-values)

The C++ lowering stages an independent input before evaluating the callback
and its captures. It moves the private payload into the selected group after
classification. A retained owner can provide a stateful borrowed method
under the existing synchronous callback contract.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 1,253 output fields agreed. The fixture covers 64 input pairs with both fixed and owning inputs, plus duplicate keys, empty input, booleans, nested owning strings, byte-string keys, and integer-constrained generic keys. It compares groups by key and checks ordered contents. |
| Callback behavior | The effect trace confirms once-only receiver and fallback evaluation, original indices, and ordered callbacks even when the result is discarded. A borrowed classifier preserves its state across calls. Eight invalid forms were rejected. |
| Runtime memory | Clang and GCC matched the reference under UBSan at `-O2`. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Both Valgrind runs reported 4,178 allocations and frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 227 frontend translation units and 739 reported function-name entries. The generated fixture had 76 entries, eight verified modeled memory functions, zero Red findings and zero unsafe vouches. |
| CLI | `pomec emit`, `check`, `build` and `run` passed. The public command suite rejected Red on ten paths. Missing reports and unsafe vouches blocked `check`, `build` and `run`. |

The regression group covered collection methods, existing array algorithms,
range replacement, KIR callback validation and native reference imports.
The standalone LSan result covers the exact generated C++ that passed
both checker revisions. In-sandbox LSan subtests skipped after the runtime
reported its ptrace restriction.

## Single-pass partition probe

The `-O0` workload partitioned an owning array of 256 long strings, half
shorter than 40 bytes. The control applied two complementary `filter`
predicates. Both programs printed `128128`, encoding the two group lengths.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Two filters | 2,077 | 202,656 |
| Single partition | 796 | 146,464 |

The single pass saved 1,281 allocations (61.7%) on this workload. Both
runs ended with zero live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10, and
Valgrind 3.18.1. Both Kenbi binaries reported 0.2.0 and were built in release
mode from their committed archives.

| Kenbi revision | Binary SHA-256 |
| --- | --- |
| `facefe6c272334593a5ef124db1aac88d5a3afd8` | `57ec885403e6355fbe265279189e5e0aaf0aea70b384bb0bce60997e268da4c8` |
| `b2b71d60c0f997efdb4ea032b45048e22dbf8558` | `aec6b4574dd1909b0f85afc8fda66d8fe04d2be1cab7efba33fda43071bedb61` |

The second revision checks configured function-pointer contracts against
assignments and initializers and resolves calls through some locally stored
function pointers. The regular JSON report and the source-annotation, native
borrow and target paths used by Pomeranian were unchanged in the reviewed
source diff. The generated fixture was byte-identical across both revisions.

Both revisions reported `UNVALIDATED_INDEX` on one `std::unordered_map`
subscript using a callback-computed key. The checked variant uses
`try_emplace`, which expresses the associative lookup and insertion directly.
The report contained zero findings with ownership, bounds and initialization
enabled.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayBucket' -count=1 -v -timeout=20m
go test -buildvcs=false ./kir -run '^TestArrayBucket' -count=1
```

See the [machine-readable record](array-buckets.json) for fixture and artifact
hashes and the recorded sanitizer, allocation and public command results.
