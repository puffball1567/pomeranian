# pomec command verification

Date: 2026-11-21. Distribution version: **0.1.0-dev**.
The language is Pomeranian; its canonical compiler command is **pomec**.

## CLI and build identity

`tools/pomec` uses the shared source driver. Existing `tools/pomeranian`,
`tools/hakuryu` and `tools/kir-source` remain compatibility entrypoints with
identical source options and compilation behavior. New bundles contain `pomec`,
`pomeranian-bindings` and `pomeranian-frontend`. Helper, language and KIR names
retain their respective meanings.

The bootstrap, manifest validation, smoke script, CI selection and current
command documentation use the canonical compiler identity. Historical manifests
can still be read with the recorded `pomeranian` artifact name. Mixed artifact
sets and a compiler alias substituted for a required helper are rejected.
Historical source packages and verification records retain their original names.

Focused source CLI, bootstrap, bundle, distribution, source compiler, canonical
and legacy CLI tests pass, as do the capability-report tests and Go vet for the
changed support/CLI packages. Direct public-command invocations confirm the
`pomec 0.1.0-dev` version and `Usage of pomec` help label. Two source examples
produce byte-identical C++ and KIR through the new and previous drivers:
**4 compared source artifacts**, using the checked frontend.

## Native verification

A fresh release checker built from committed Kenbi revision
**fa2aa400422643593f09070c6cf9f200788c5216** passes the static positive controls
and checks all **218 translation units / 692 reported function-name entries**
before frontend C++ compilation. All three axes run in file mode, with no
findings or unsafe vouches. Modeled frontend memory counts remain **0**,
separately from file-wide analysis. Invalid controls are analyzed only.

The [schema-2 smoke report](pomec-command.json) records relocated `pomec` and
external symlink lookup, version queries with an empty PATH, source and KIR
output, invalid source and missing frontend. All **3 examples × 6 modes =
18 native executions** print `42`. Generated C++ hashes for all three examples
match [the preceding candidate record](source-candidate.json).

O0/O2 UBSan and O0/O2 ASan+UBSan runs produce no diagnostics. All **6 full
Valgrind runs** report **0 errors / 0 bytes / 0 blocks at exit**. Each pure-source
example has 2 allocations / 2 frees / 76,800 allocated bytes; the native owner
example has 3 / 3 / 76,864 at each optimization level. The native API header has
23 modeled/verified memory functions and its generated caller has 6/6.
ASan leak detection is disabled; LSan is not run by this smoke profile. These
scoped results are not whole-language or arbitrary-library safety claims.

## Retained artifacts

The checked bundle is retained at `build/pomec-bundle/`. Its manifest records
**1269 implementation/module inputs**. The frontend binary is unchanged.

| Artifact | SHA256 |
| --- | --- |
| pomec | `b1f72cc7c26ffa4dd3c6aa8c4de9aa6f0755109e507db127f3dffa50f28fa7f3` |
| pomeranian-bindings | `2d380c83189177b0cdba8b0c035116ed50e5f43af195af966aff305873a2374a` |
| pomeranian-frontend | `48d2804c37d127318dbbe122718befb5185a5a50154bee47109b65b34a008d78` |
| Build manifest | `6a037d120609d209c41c6a24711a2b4fd8238c87af4da0bd69c8e8f51db7a85e` |

Use [getting started](../getting-started.md) for the checked build and invocation
sequence. To query the retained bundle:

```sh
build/pomec-bundle/pomec -version
```

The [release checklist](../release-v0.1.md) still applies. This command rename
does not publish a release or choose a project license.

## Temporary artifacts

After verification, task-owned checker/dependency copies, Go/Nim caches, native
outputs and raw logs were removed: **3,102 files / 267 directories /
176,398,336 allocated bytes (168.23 MiB)** across unique inodes,
including directories. Unrelated temporary files and previous checked artifacts
were retained. The new checked bundle and public verification records remain.
