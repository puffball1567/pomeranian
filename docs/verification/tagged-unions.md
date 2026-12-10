# Tagged scalar union verification

Verified on 2026-12-06 with Linux x86_64, Go 1.26.10, Clang 14.0.0 and
Valgrind Memcheck 3.18.1.

The clean Kenbi checkout matched the previous verification baseline at
`9de7dfb22eed1777076e42e82f651ec46b91fd25`. The release build used
Nim 2.2.10 and reported `kenbi 0.3.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.

| Component | SHA-256 |
| --- | --- |
| Kenbi release executable | `7715fd37a094cd5e41a56f5d8aedab4dc5dabc7225ea50446f76afd26f2efca3` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Before compilation, Kenbi accepted all 243 frontend translation units with
file-wide ownership, bounds and initialization checks. The generated
freestanding translation unit passed those axes and tagged-union analysis.
Removing the three discriminant guards produced three `TYPE_CONFUSION`
diagnostics at the corresponding reads. The unguarded code was used only as
checker input. The pre-existing checked array-read variant workflow also passed.

| Check | Result |
| --- | --- |
| Freestanding C++ comparison at `-O0` and `-O2` | Matched the handwritten C++ result after member changes, copying, inactive reads, boundary integers and an active `false` |
| Separately linked `-O2` C ABI library | Matched the handwritten C++ union on eight runtime inputs across both member types |
| Linux x86_64 object audit | Both freestanding objects had no unresolved symbols or writable static data. The compiler folded the constant-input example at `-O2`. |
| ASan and UBSan at `-O0` and `-O2` | No diagnostics in the generated freestanding code or its reference harness |
| Valgrind Memcheck | 0 errors and 0 bytes in use at exit for the frontend and the generated programs at `-O0` and `-O2` |
| LSan | The runtime reported a ptrace restriction. Valgrind supplied the leak check. |

The C ABI fixture exchanges scalar arguments and results. Its native union
stays inside the implementation. These results cover the tested trivial
members and target toolchain.

Run the workflow from the repository root with a checked compiler bundle.

```sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/verify-workflow-commands.py \
  --driver build/pomeranian/pomec --kenbi /path/to/kenbi \
  --report workflow.json
```

The JSON report binds the fixtures and executables by SHA-256 and records the
union cases under `freestandingTaggedUnions`.
