# Koichiro v0.4.0 migration verification

The compiler uses the Koichiro invocation, source markers and report identity.
KIR version 2 carries the renamed checker requirements. Earlier versions and
unknown fields are rejected during transport. See the
[migration guide](../koichiro-migration.md) for command and configuration names.

## Checker identity

The checker was built from the `v0.4.0` tag at commit
`1627c20e5f5ddb8f74ed98d92f28961e4f98f739`, tree
`e921fc750c0b1a2fc3ff36a27cc73241b0af5c0b`, in release mode with Nim 2.2.10
and checksums 0.2.2. The executable reports
`koichiro 0.4.0 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and has SHA-256
`0adb8810241b2b4b8e87485e19e00a801e06d47fb12a066913630f7a6b625650`.

The previous verified checker was Kenbi v0.3.4 at
`52894c197c3debf26fea3b5af6edeb6406eca02d`. The release comparison covered
the renamed report envelope, contract-set identity, configured safety
reports, marker spelling, and the corrected source line for a reference-count
scope-exit finding.

## Verification

The release build was exercised on Linux x86-64 with Go 1.26.10, Clang
14.0.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Frontend gate | Ownership, bounds, and initialization ran at file scope across 246 translation units and 867 reported function-name entries. Zero Red findings and zero unsafe vouches. |
| Annotation inventory | The compiler parser and the release annotation registry agreed on the 53 directives. Fifty-two have a direct source form and one remains pending. The released `strip` command recognized the complete inventory. |
| Release diagnostic | The static reference-count control reported `COUNT_LEAK` at the function's closing line, line 79. |
| Bootstrap and tool selection | Bootstrap found `koichiro` on PATH and built a fresh bundle. `pomec doctor` reported the expected release. Checks passed through installed settings, PATH, `KIR_KOICHIRO`, and explicit project settings. The old checker flag, source marker, and project tool key were rejected. |
| CLI gate | The public command matrix rejected Red on ten paths. Separate build controls for Red, missing reports, unsafe vouches, and unexpected tool identity all preserved an existing output and cleaned the staging directory. |
| C++ comparison and memory | The release smoke suite exercised 18 native runs across quickstart, modules, and native strings. Results matched handwritten C++. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Standalone LSan on a checked scalar-conversion program printed `42` and exited cleanly outside the ptrace-restricted sandbox. |
| Scoped contracts | The analysis-axis suite passed four differential examples and ten incomplete-scope controls using one release checker. Reference contracts, named contract packages, and native lock hand-off passed their success and rejection cases. |
| Public workflows | Project initialization, tool discovery, source testing, formatting, bindings, and dependencies passed. Checked freestanding objects, atomics, tagged and native unions, and MMIO passed. The MMIO suite exercised 8-, 16-, 32-, and 64-bit accesses and rejected invalid register accesses before object publication. |
| Regressions | Thirty-five frontend groups passed. All 806 existing KIR groups passed, and the new transport rejection test passed on a focused rerun after its older-version fixture was corrected. The compiler package's four affected legacy LSan cases were rerun with non-PIE test binaries. They reached the explicit ptrace skip, and their other native modes passed. Coverage report tests verified the historical goals and the new catalog spelling. |
| Source distribution | A local candidate was built from the checked bundle and release smoke report. The source archive checksum passed verification. |

The build manifest SHA-256 was
`585faf8d9a20e48884ddbb2a66d6383cdeeb8ba9d4ec10c55a8e61db80f3f1c4`.
The release smoke report SHA-256 was
`fd8fb89f57e7860bb88e1fc2d1f284d54e99cc6f914c6c2f330f24efbab4acc4`.

## Reproduce

```sh
go run -buildvcs=false ./tools/pomeranian-bootstrap -koichiro /path/to/koichiro -out build/koichiro-verification
python3 scripts/verify-bootstrap.py --bundle build/koichiro-verification \
  --koichiro /path/to/koichiro --report build/koichiro-smoke.json
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./kir -timeout=30m
```
