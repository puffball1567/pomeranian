# Development source-candidate verification

Date: 2026-11-21. Version: **0.1.0-dev**. This record covers the local source
candidate and its matching checked build. It does not announce a public release
or change language capability counts.

## Build and native execution

A fresh release build of committed Kenbi revision
**fa2aa400422643593f09070c6cf9f200788c5216** checks the static positive controls
and all **218 frontend translation units / 692 reported function-name entries**
before C++ compilation. Ownership, bounds and initialization run in file mode;
there are no findings or unsafe vouches. Modeled frontend memory graphs remain
**0**, separately from the file-wide analysis. Invalid controls are analyzed,
never compiled or executed.

The build records **1268 implementation/module inputs**. The shared
inventory now includes nested tool implementations as well as frontend,
internal and KIR source. The source tree and tool identities are compared before
and after building. The generated frontend binary matches the previous bootstrap
record; frontend C++ implementation and language semantics are unchanged.

The schema-2 [smoke report](source-candidate.json) binds the build manifest,
three binary identities, selected tools and **7 example/script inputs**.
All **3 examples × 6 execution modes = 18 runs** print `42`:

| Example | Reported functions | Modeled / verified | Valgrind allocations / frees / bytes, at each O0/O2 |
| --- | ---: | ---: | --- |
| Fixed-array sum | 23 | 0 / 0 | 2 / 2 / 76,800 |
| Source modules | 23 | 0 / 0 | 2 / 2 / 76,800 |
| Native string arrays | 46 | 6 / 6 | 3 / 3 / 76,864 |

The native API header independently reports **37 functions / 23 modeled /
23 verified**, with all three axes enabled. Each generated unit passes its
Kenbi gate before native compilation. Native modes are O0/O2 with UBSan,
ASan+UBSan O0/O2 and full Valgrind O0/O2. All six Valgrind runs report **zero
errors and zero bytes/blocks at exit**. ASan leak detection is disabled; this
matrix does not run LSan and claims no new LSan leak-free evidence. These are
smoke workloads, not performance or arbitrary-library safety measurements.

Version queries with an empty PATH, relocated bundles, driver symlink lookup,
public KIR generation, invalid-source rejection and missing-frontend rejection
also pass. No intentional native crash path is executed.

## Source snapshot and round trip

The archive contains **4,701 source files / 19,760,554 uncompressed
source bytes**, plus three metadata/evidence entries. Compressed archive size
is **4,892,966 bytes**. Every one of the **4,704 archive entries** was
checked for relative path, regular-file type, zero owner IDs and normalized
timestamp. Source contents, sizes and executable modes match `candidate.json`.
The external metadata and embedded evidence copies match their recorded hashes.

Extracting the archive and running the packaged tool against the extracted
source produces an **identical archive and identical candidate metadata**.
The archive checksum is:

```text
0a2466ab2d784caccbefb310576d2275f236ac71843c7e49632078f9153f5fea  pomeranian-0.1.0-dev-source.tar.gz
```

The extracted module lists **25 Go packages** with `-buildvcs=false`. Its bundle,
distribution, bootstrap, source CLI and distribution CLI tests pass. This checks
source completeness for the prepared path; it is not a second native bootstrap
or a full repository regression. The round trip uses the same Go/compressor
toolchain and same binary/smoke evidence. It does not claim reproducible native
binaries across hosts.

Unit tests cover **20 stale/incomplete-evidence variants**, changed source after
capture, archive normalization, source links, unsupported files, output overlap,
cancellation and existing output. They include missing modeled native ownership
and unbalanced allocation evidence. A direct CLI check against the previous
bundle also rejects its stale implementation inventory without creating output.
The presence of a license file is tested separately and never grants approval.

The complete fast-CI Go package selection passes locally, including declaration
parsing/discovery (**91.846 s**) and capability reports (**21.790 s**).
`go vet` passes for the same selection. CI now includes the new bundle,
distribution and distribution CLI packages. A first hosted CI pass remains
pending; these local results do not substitute for it.

## Recorded identities

| Item | SHA256 |
| --- | --- |
| pomeranian | `dd8ff46c2f06a36b7b213e8b416cddca7ad27fad9c3329741830ee4b874701ff` |
| pomeranian-bindings | `1d315dcbb0eb8ee85f9d6821e1e78bda15ef25fd8130f7cd4f8d18111d1c0e27` |
| pomeranian-frontend | `48d2804c37d127318dbbe122718befb5185a5a50154bee47109b65b34a008d78` |
| Build manifest | `114f6f958df76f4744bfb49ea20e1f2d333f89d217411069088ab837e8b5fe30` |
| Smoke report | `f6ee3b6301a36c62ac9ba4dd0de5ded2dc99a5f315f3f6b46361ecd986b295c3` |
| Source-tree inventory | `91604005b1cba58d6621a9e34592dd454dc56e646e41399cf83baf72e5f8a093` |
| Selected Kenbi executable | `0773d31beea1d05bb6d240bcc2fa9845bfacec34afe5cc01bef890fabe17f4e4` |

The checked bundle is retained at `build/pomeranian-next/`. The local candidate
is retained at `dist/pomeranian-0.1.0-dev-candidate/`, including `SHA256SUMS` and
`candidate.json`. Neither directory is a published release. The candidate has
`status: development-candidate`, `redistributionApproved: false` and
`licenseFileIncluded: false`; project licensing remains unresolved.

The snapshot predates this verification document, its separately published
smoke-report copy and the links added with this record. Its embedded
`release-evidence/smoke-report.json` contains the exact report hashed above.
The file inventory describes the frozen snapshot, not later documentation edits.
Hashes establish consistency, not signed authenticity or license provenance.

Tools: Linux x86_64, Go **1.26.10**, Clang **14.0.0** with libstdc++,
Nim **2.2.10** for the checker build and Valgrind **3.18.1**.

## Reproduction

Follow the three commands in [local source candidates](../source-distribution.md)
with new output directories and stable source/tool inputs. The source package
includes its build manifest and schema-2 smoke report as relative-path evidence.
The [release checklist](../release-v0.1.md) retains licensing, source provenance,
Kenbi availability, hosted CI and publication requirements.

## Temporary artifacts

After verification, the task-owned scratch directory and its checker/dependency
copies, extracted/repacked candidates, Go/Nim caches, native outputs and raw logs
were removed: **9,387 files / 488 directories / 319,590,400 allocated
bytes (304.79 MiB)** across unique inodes, including directories.
Unrelated temporary files were retained. Both checked development bundles and
the retained local candidate remain outside source control.
