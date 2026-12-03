# Signed CLI index false positive

Observed: 2026-11-18, Kenbi 0.1.3 source inventory SHA-256
`921d839befa0d6d7bc6d1ccb4804707c250b5200832033809c6d84669e5fc321`.
Inventory hashing uses sorted relative filenames, NUL, full bytes and NUL.

The following static-only reproduction reports `INDEX_MAYBE_NEGATIVE` on
`argv[i]`:

```cpp
// @kenbi
#include <string>
// @counted_by(argv: argc)
int main(int argc, char** argv) {
  for (int i = 1; i < argc; ++i) {
    const std::string arg = argv[i];
    if (arg == "--source" && i + 1 < argc) {
      const std::string value = argv[++i];
    }
  }
  return 0;
}
// @spatial
// @initcheck
```

Run `kenbi --format=json repro.cpp -- -std=c++20` with the matching source build.
The program has a counted `argv` extent and file-wide bounds opt-in. The reported
reason is that the signed index is bounded above but has no proven lower bound.

The index starts at one and is only incremented. The loop guard establishes
`i <= argc - 1`; since `argc` is an int, the loop increment cannot exceed
`INT_MAX`. The inner preincrement additionally requires `i + 1 < argc`, so
both the addition and increment remain representable and below the extent.
For `argc <= 1`, the body is never entered. Thus an executed index cannot be
negative. This is a bounds-analysis false positive, rather than a missing
counted-buffer contract or a demonstrated memory defect.

The frontend CLI now spells its loop guard as `i >= 1 && i < argc`. That explicit
lower-bound condition is equivalent for this increment-only loop and passes
the same checker. No mandatory axis is disabled and no unsafe vouch or suppression
is added. [The feature verification](method-overload-inference.md) records the
full compiler gate and the CLI argument regression results. The reproduction was
checked statically; it is not an intentional runtime crash test.
