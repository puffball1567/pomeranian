# Transitive source package verification

Profile: hosted Linux x86_64 with Go 1.26.10, Clang 14.0.0 and libstdc++.
Kenbi 0.3.0 was built in release mode with Nim 2.2.10 from the committed
`064999078ea0ffeb2aed9f68b02e7c6a09b66bf5` tree. The diff from
`e784586001b9b8266d3b896dcde129c0519e4a45` covers release automation and
third-party notices and licenses.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `bc05f18aba6e00695eece0b7c92fa138a526c53b519e13269f0c6214f46630db` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

The frontend passed the static positive controls and file-wide ownership,
bounds and initialization checks for 239 translation units before native
compilation. Kenbi reported 818 function-name entries, zero Red results and
zero unsafe vouches.

- Two application aliases selected the same library source. The library's
  relative helper imported a child declared in `pomec.package.json`.
  Both aliases initially used 1.2.0 of that child.
- Updating one alias moved its child to 1.3.0 within `^1.2.0` and kept the
  other alias on 1.2.0. The application returned `84` before and `105` after
  the update, matching independently written C++. A fresh checkout restored
  the same nested lock and returned `105`.
- `pomec deps` reported each source path once across the two resolutions.
  An application import of the child by its private package name failed.
- Removing one alias kept the other alias and its dependencies usable.
  Removing the final alias removed all unreachable source snapshots.
- Unit tests passed for cycle rejection and rollback, remote manifests that
  specify local paths, and restoration of a legacy lock for a repository that
  contains a manifest.
- The existing compiler-command and workflow-command matrices passed.
- The generated program with both child versions passed ASan and UBSan with
  no diagnostics. ASan leak detection was disabled. Full Valgrind 3.18.1
  reported zero errors and zero bytes in use at exit.

See [source packages](../source-packages.md) for the manifest, installation
and scoped import behavior.

## Named import aliases

`TestCPPFrontendInstalledPackageImportAliases` installs a tagged Git package
and imports a function, constant and type under local names. The same entry
imports a relative module with an alias. The generated executable prints `42`,
matching separately compiled handwritten C++. The frontend rejects selecting
an unexported name and binding the same alias from a relative module and a
package. The existing relative-import differential and rejection tests passed.

The Linux x86_64 run rebuilt Kenbi 0.3.0 in release mode with Nim 2.2.10 from
the same `064999078ea0ffeb2aed9f68b02e7c6a09b66bf5` revision. The Kenbi binary
SHA-256 was `07f414324e31634451ccc9c24eb23a536da6bfb12a41bcbbfc48af1af98775f6`.
The frontend gate covered ownership, bounds and initialization for all 239
translation units and reported zero Red findings.

Clang 14.0.0 at O2 with UBSan, ASan with UBSan, and the full Valgrind 3.18.1
check all passed. ASan leak detection was disabled. Standalone LeakSanitizer
was skipped after its runtime probe reported a ptrace error.
