# Target toolchain profile design

Pomeranian separates the host that runs the compiler from the target that
receives generated code. A target profile selects the compiler driver, C++
standard library, ABI family, runtime mode and sysroot; directory placement
does not select a target or a feature.

The implemented hosted CLI uses the explicit version-1
[JSON project format](project-files.md), currently accepting only
`linux-x86_64`. The wider profiles and TOML sketches below describe the planned
target model, not additional accepted native CLI configuration. Unsupported
targets are rejected rather than silently compiled for the host.

## Planned profiles

| Target | C++ driver | Standard library / ABI | Default mode |
| --- | --- | --- | --- |
| `linux-x86_64` | `clang++` | `libstdc++`, GCC-compatible ABI | hosted |
| `windows-x86_64` | `clang-cl` | MSVC STL and MSVC ABI | hosted |
| `macos-arm64` / `macos-x86_64` | Apple Clang | `libc++` | hosted |
| `freestanding-*` | `clang` cross driver | no C++ standard library | freestanding |

The profile is selected explicitly or by the target OS/architecture. The
Linux default is Clang with `libstdc++` so that distribution C++ packages are
usable without requiring GCC as the frontend. `libc++` remains available as a
project override. Windows uses `clang-cl` with the platform SDK rather than
pretending that Linux `libstdc++` is portable to MSVC binaries.

```toml
[target]
os = "linux"
arch = "x86_64"
profile = "clang-libstdc++"

[target.cpp]
standard = "c++20"
exceptions = false
rtti = false
```

Cross compilation adds an explicit sysroot and target triple; it does not
change source semantics:

```toml
[target]
triple = "aarch64-linux-gnu"
sysroot = "<path-to-aarch64-sysroot>"
profile = "clang-libstdc++"
```

Freestanding profiles reject hosted standard-library dependencies and select
the existing runtime-free ownership/storage rules. Toolchain availability is
validated before a native build. A future optional target matrix may report
missing toolchains as environment skips; the CLI must reject unavailable
profiles rather than silently use the host or claim successful coverage.

## ABI boundary policy

`import cpp` accepts both C and C++ headers. A C-style opaque handle and
`extern "C"` function remain a C ABI surface even when included from C++.
C++ classes, templates, overloads and standard-library objects use the C++
toolchain selected by the target profile. An explicit `export c`
surface is required when a declaration is intentionally published as a stable C
boundary.

Source directory names such as `targets/cpp/` are organization conventions
only. The compiler uses explicit target annotations or build configuration;
placing a file in a directory never silently changes its meaning.

## Verification plan

Each profile is tested with the same KIR digest and handwritten oracle where
the toolchain exists. Hosted profiles run ordinary differential and native
memory gates. Freestanding profiles additionally inspect object symbols,
static-data/runtime dependencies and target-specific link constraints. Cross
target failures must identify the selected profile, triple and sysroot rather
than silently falling back to the host compiler.
