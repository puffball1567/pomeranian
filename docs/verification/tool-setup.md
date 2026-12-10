# Tool setup verification

Date: 2026-12-04. Profile: Linux x86_64, Go 1.26.10, Clang 14.0.0
with libstdc++.

## Checker baseline

Kenbi 0.3.0 was built in release mode with Nim 2.2.10 from the committed
`e8e5a3f98de7eb65d7b5d04feb29020e67a71025` tree. Compared with
`1ab2e9dbf2a5da025f1409b5bdfb2f817123a1a3`, the checker entry point gains a
Windows UTF-8 console setting. Other changes affect CI and GCC selection in a
test. The diff contains no changes to Linux analysis or JSON report fields.

| Tool | SHA-256 |
| --- | --- |
| Kenbi release executable | `a164f6d1c2342b66e34c14a1c5c4b6fa1462337438226640b49caddd2d62a7f8` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Bootstrap selected Kenbi on PATH. The static positive controls passed before
Clang ran. Kenbi reported full file-wide ownership, bounds and initialization
scope for 239 translation units and 817 function-name entries. The report had
zero Red findings, modeled memory functions, verified memory functions and
unsafe vouches. The modeled counters count analyses within Kenbi's memory model.

## Setup and native checks

- A fresh bootstrap discovered Kenbi on PATH and saved its path and Clang's
  path. A relocated bundle worked through a driver symlink from a separate
  directory. `pomec doctor` and both binding entry points located their saved
  tools with PATH empty of development tools.
- With Kenbi absent from PATH, `init`, `run`, `test`, `check`, `emit` and
  `build` worked without tool flags. The generated and committed quickstarts
  printed `42`. Modern and legacy KIR emission matched byte for byte.
- An installation without the settings file used PATH. An unavailable saved
  checker stopped the build before creating an executable even with a working
  checker on PATH. Environment, project and command-line overrides selected the
  expected checker. Bootstrap displayed installation guidance when it could
  find no checker.
- The public compiler command, workflow, project and native-build matrices
  passed. The command matrix verifies that a Red checker report blocks
  artifact publication. Focused package tests and `go vet` passed.
- The bootstrap smoke matrix matched handwritten C++ in all 18 executions.
  At O0 and O2, runs with UBSan, ASan+UBSan and Valgrind 3.18.1 passed for all
  three examples. The six full Valgrind runs reported zero errors and zero
  bytes in use at exit. Standalone LSan at O2 also passed for the quickstart
  with output `42` and zero diagnostics. The LSan run used a process
  environment with ptrace available.

## Reproduction

Put the selected release checker on PATH and provide Go 1.26.10 and
`clang++`. Start with a new output directory. Run the subsequent commands
with `KIR_KENBI` unset to exercise the installed defaults.

```sh
GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomeranian-bootstrap \
  -out build/tool-setup
build/tool-setup/pomec doctor
build/tool-setup/pomec run examples/quickstart/main.pome
python3 scripts/verify-bootstrap.py --bundle build/tool-setup \
  --kenbi "$(command -v kenbi)" --report build/tool-setup-smoke.json
```
