# Source registry verification

Profile: Linux x86_64, Go 1.26.10, Clang 14.0.0 and libstdc++. Kenbi 0.3.0
was built in release mode with Nim 2.2.10 from the previously verified
revision `064999078ea0ffeb2aed9f68b02e7c6a09b66bf5`.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `745796bafb07f54eefe9e47cd6dd166582a03e1cb80ba7e5b544b0d603e9f20e` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

The frontend bootstrap passed static positive controls before C++ compilation.
Kenbi reported file-wide ownership, bounds and initialization checks for 239
translation units and 818 function-name entries, with zero Red results and
zero unsafe vouches.

Focused Go tests and `go vet` passed. Tests cover named and multi-package
installs, default caret requirements, explicit version selection, and
pinned repository selection after catalog changes. The HTTPS reader was
tested with a controlled HTTP transport, including rejection of a downgrade
redirect and a local repository entry. Catalog validation rejects duplicate
keys and malformed entries.

The command-line test used a catalog in a directory separate from the
consumer and a local Git repository. The catalog selected the repository
and its nondefault entry file. With only `pomec install mathkit`, the project
locked 1.2.0 with a `^1.2.0` requirement. Installation by name and fresh
checkout restoration both succeeded after the catalog file was moved.

`pomec update mathkit` then selected 1.3.0 within the saved range, and
`pomec install mathkit@2.0.0` explicitly selected the next major release.
The generated programs returned `42`, `63` and `84`, matching independently
written C++. The direct Git install form also reproduced `42`.
After uninstall, the old import was rejected.

The generated 1.3.0 program passed ASan and UBSan with no diagnostics. ASan
leak detection was disabled. Full Valgrind reported zero errors and zero
bytes in use at exit.

See [source packages](../source-packages.md) for the catalog format and
commands.

## Catalog search

Tests cover ranking by name and keywords, alphabetical tie-breaking, multiple
query words, Japanese descriptions, and catalog metadata validation. The
installed CLI returned the expected matches with Git and the native tools
absent from PATH. A search on a fresh project created no dependency state.
Installing a search result from a local Git repository succeeded, and a
subsequent search preserved the installed project's lock byte for byte.

The cross-source search tests cover result counts and links, a per-source
display limit, and continued reporting after a service returns HTTP 429.
For a live check, `pomec search -limit 2 sqlite` ran outside a project and
returned matches from the public vcpkg registry, Conan Center, GitHub and
GitLab.com on December 5, 2026. The command reported 10 vcpkg ports and 8
unique Conan Center recipes for that query.
