# Source package version verification

Profile: Linux x86_64, Go 1.26.10, Clang 14.0.0 and libstdc++. Kenbi 0.3.0
was built in release mode with Nim 2.2.10 from the previously verified
revision `064999078ea0ffeb2aed9f68b02e7c6a09b66bf5`.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `7e39d8855ad4ba3ded29ccca22688d646e4ddc85278d3d72de110762274230ca` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

The unchanged C++ frontend was checked before a parallel Clang build in a
temporary checkout. Kenbi reported all three mandatory axes across 239
translation units and 818 function-name entries, with zero Red results and
zero unsafe vouches.

Focused Go tests and `go vet` passed. Unit tests cover prerelease ordering,
build tag precedence, invalid tags, comparison groups, and prerelease
requirements from library manifests. A separate comparison against
`node-semver` 7.6.3 matched all 8,760 cases in the shared, tested syntax.
Explicit build-label selection is checked separately against Git tags.

The command-line test used a repository with stable, prerelease and
build-labeled tags. A bare install chose 1.2.0 while 2.0.0-rc.2 was
available. A requirement of `>=2.0.0-rc.1 <3.0.0` selected 2.0.0-rc.2
and then updated to 2.0.0-rc.10. The resolver excluded 2.1.0-beta.1
because that triplet was outside the prerelease opt-in.

A fresh checkout restored 2.0.0-rc.10 after the stable 2.0.0 tag appeared.
An update selected the stable tag, and an exact build selector independently
installed 1.2.0+linux.1. The resulting native programs returned `42`, `63`,
`84`, `105` and `126`, matching an independently written C++ reference.

The generated 2.0.0-rc.10 program passed ASan and UBSan with no diagnostics.
ASan leak detection was disabled. Full Valgrind reported zero errors and zero
bytes in use at exit.
