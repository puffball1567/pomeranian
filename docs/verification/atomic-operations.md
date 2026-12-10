# Scalar atomic operation verification

The hosted Linux x86_64 profile was tested with Go 1.26.10, Clang 14.0.0,
GCC 11.4.0 and libstdc++. Kenbi 0.3.0 was rebuilt in release mode with
Nim 2.2.10 from `bc9b3f714624c2bf447ea407dc25b63989b8d459`. Its diff from
`064999078ea0ffeb2aed9f68b02e7c6a09b66bf5` changes the README translations
and changelog.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `7a625ca8de03640ce74ade6b91bc864c869ae25210cfad1f02d9d2a626d01967` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Kenbi passed the positive controls before native compilation. Ownership,
bounds and initialization checking covered 240 translation units and 821
reported function-name entries. The report contained zero Red findings.

The source regression exercises load, store, exchange, fetch-add and
fetch-sub, including a nested update and an update followed by a load in the
same expression. It checks wraparound for unsigned 32-bit, signed 64-bit
and unsigned 64-bit values. Generated C++20 using `std::atomic_ref` and the
independent `std::atomic` reference both print `1005`. Clang O0 and O2,
GCC with UBSan, Clang ASan with UBSan, and full Valgrind 3.18.1 passed.
ASan leak detection was disabled. Valgrind checked all leak kinds.

The frontend rejects a reference before its declaration, a read-only or
temporary operand, an unsupported width, a mismatched value type, and missing
or invalid memory orders. KIR independently checks atomic operation shape,
storage mutability, integer invariant interactions and C++ backend selection.
The public compiler-command
and workflow-command matrices passed. `pomec run` on the example in
[integer atomics](../cpp-atomics.md) printed `42`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAtomic(Operations|Rejections)$' -count=1 -v -timeout=20m
```

## Compare-exchange and fences

The same hosted profile was tested with Kenbi 0.3.1, rebuilt in release mode
with Nim 2.2.10 from `9de7dfb22eed1777076e42e82f651ec46b91fd25`. The changes
since `bc9b3f714624c2bf447ea407dc25b63989b8d459` cover version metadata and
documentation. The checker implementation was unchanged.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `f03c340620e161d575844b8df9ca853151f420e67dfa24740bdc6f48123b84f0` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Before native compilation, Kenbi passed its positive control and checked
ownership, bounds and initialization across 240 translation units and 822
reported function-name entries, with zero Red findings. Both the generated
C++ and the handwritten reference passed their Kenbi checks before compilation.

The generated C++ and independent `std::atomic` reference both print `84`.
The regression covers successful strong exchange, failed strong and weak
exchange with the observed value, operand evaluation order, explicit and
defaulted failure orders, and both fence operations. Clang O0 and O2,
GCC with UBSan, Clang ASan with UBSan, and full Valgrind 3.18.1 passed for
both the new and prior atomic fixtures. ASan leak detection was disabled.
Valgrind checked all leak kinds.

Seven new source rejection cases cover invalid failure orders, mismatched
types, missing or dynamic orders, wrong fence arity and void results used as
values. KIR tests cover the memory-order combinations of both exchange forms,
the result shape and backend selection. The public compiler-command and
workflow-command matrices passed. The [compare-exchange example](../cpp-atomics.md)
printed `42` under `pomec run`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAtomic' -count=1 -v -timeout=20m
```

## Integer widths, boolean flags and target traits

The hosted Linux x86_64 profile used Go 1.26.10, Clang 14.0.0, GCC 11.4.0
and libstdc++. Kenbi 0.3.1 was rebuilt in release mode with Nim 2.2.10 from
`9de7dfb22eed1777076e42e82f651ec46b91fd25`, the same source revision as the
compare-exchange verification. The checkout was clean.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `2c3d98d7a6678610d8ff86b57d49b19b214d52bc6c593a6c0a21a02bf2286b23` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Before native compilation, Kenbi passed its positive control and checked
ownership, bounds and initialization across 240 frontend translation units
and 824 reported function-name entries, with zero Red findings.

The [bit flags example](../cpp-atomics.md#target-traits) printed `6` with
`pomec run`. A `pomec check` with an impossible alignment assertion failed
before native compilation and included the failed condition in its diagnostic.

Across eight integer types and `boolean`, the generated C++ matched the
handwritten `std::atomic` reference and printed `931`. Both inputs passed
Kenbi before compilation. The fixture checks previous and updated bitwise
values, signed and unsigned wraparound, exchanging and comparing boolean
flags, and the C++ implementation's lock-free and alignment traits.

The new and prior atomic fixtures passed Clang O0/O2 with UBSan, GCC with
UBSan, Clang with ASan and UBSan, and Valgrind 3.18.1 with all leak kinds
enabled. The LSan positive control reported a ptrace restriction, so the LSan
mode was skipped. Valgrind provided the leak-check evidence.

Nine new frontend rejections cover integer-only fetch operations, operand
type and order errors, malformed trait queries and a runtime operation in a
static assertion. KIR tests check the operand types, trait metadata, constant
expression handling and backend selection. The public compiler and workflow
command matrices also passed.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Atomic|LayoutQueries)' -count=1 -v -timeout=20m
```

## Hosted shared atomic storage

Linux x86_64 verification used Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
libstdc++. Kenbi 0.3.1 was built in release mode with Nim 2.2.10 from the
clean checkout at `9de7dfb22eed1777076e42e82f651ec46b91fd25`. The source
revision matches the preceding verification.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `831362e7dd54cc4faee67f0d3951f96c82913f8e762f4ff2c166ce507f4dc606` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Kenbi passed the positive control before native compilation. It reported
zero Red findings for ownership, bounds and initialization across 241
frontend translation units and 826 reported function-name entries. The
generated program and handwritten C++ reference also passed their Kenbi
checks before the native comparison.

The [Pomeranian fixture](../../internal/cppfrontendtest/shared_atomics_test.go)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/shared_atomics_reference.cpp)
both produced `2272` across 16 rounds. Each round used two concurrent
increment tasks, two waiters on one publication, and a boolean worker that
could finish after the caller cleared its handle. The fixture also exercises
bitwise operations, integer wraparound, compare-exchange, and empty handles.

The allocation test runs 64 successful and 64 failed constructions. It
observed one allocation and one release per successful construction,
including 32 updates via an alias, and no allocation on the injected failure.
The separate full Valgrind 3.18.1 run of the threaded fixture reported zero
errors and zero bytes at exit, with 308 allocations and 308 frees.
Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, Valgrind and
ThreadSanitizer passed. The TSan positive control detected its intentional
race before the clean run. LSan's positive control reported a ptrace
restriction, so the LSan mode was skipped.

Six rejection cases cover unsupported payloads, mismatched constructor
operands, wait order, wait on a local scalar, aggregate storage and public
native signatures. KIR validation also checks the hosted memory requirement,
operation shapes, read-only handle use and C++ backend selection.

The [publication example](../cpp-atomics.md#shared-atomic-storage) printed
`42` with `pomec run`. Freestanding emission rejected shared storage.
The public compiler-command and workflow matrices passed. The CMake
source inventory and generated Ninja commands include the shared-atomic
frontend translation unit.

The workflow also runs the copied-data task and channel examples through
the public Kenbi gate. Both produced `42`. Channel ring-buffer reads and
writes use checked `std::vector::at` access. The generated channel example
passed Kenbi, ASan/UBSan, Valgrind and ThreadSanitizer. Valgrind reported
zero errors and zero bytes at exit, with eight allocations and eight frees.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(SharedAtomic|Atomic)' -count=1 -v -timeout=20m
```

## Freestanding scalar atomics

Linux x86_64 verification used Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
libstdc++. Kenbi 0.3.1 was rebuilt in release mode with Nim 2.2.10 from
`9de7dfb22eed1777076e42e82f651ec46b91fd25`, the clean source revision used
for the preceding shared-storage verification.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `565613c0d40bd5df5bc3650af78b5b0fa136a110cba33605ad70a78657b28c0b` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Kenbi passed the positive control before compilation. It reported zero Red
findings for ownership, bounds and initialization across 241 frontend
translation units and 826 reported function-name entries. The generated
atomic core, handwritten C++ reference and link harness passed their Kenbi
checks before native compilation.

The [freestanding example](../../examples/freestanding-atomics.pome)
matched the handwritten C++ result `42` in all four compiler and optimization
combinations. It exercises store, load, exchange, arithmetic and bitwise
fetch operations, both compare-exchange forms, both fences and alignment.
The generated target assertions cover the `uint32` and `boolean` storage.

| Compiler | Optimization | ELF text bytes | Undefined symbols | Writable static bytes |
| --- | --- | ---: | ---: | ---: |
| Clang 14.0.0 | O0 | 7385 | 0 | 0 |
| Clang 14.0.0 | O2 | 294 | 0 | 0 |
| GCC 11.4.0 | O0 | 2455 | 0 | 0 |
| GCC 11.4.0 | O2 | 260 | 0 | 0 |

At O0, compiling with C++ exceptions enabled caused Clang/libstdc++ to
leave exception-runtime references. The checked atomic build passes
`-fno-exceptions` to the native compiler and Kenbi. An injected relocatable
object with an undefined helper symbol failed the public build audit and
left a prior object intact. The unauditable-object unit test verifies the
same publication boundary without compiling or executing its fixture.

The public workflow links the audited Clang objects and compares them with
the reference. The hosted harness around the generated core passed
ASan/UBSan and Valgrind 3.18.1. Valgrind reported two allocations, two frees,
zero bytes at exit and zero errors. Source checks rejected an undersized
compare-exchange record limit and a heap-backed `Atomic<T>` in the
freestanding profile.

The O2 assembly emitted by `pomec` assembled into a second ELF object with
294 text bytes, no undefined symbols and no writable static storage.
The freestanding source test and the hosted scalar atomic regressions passed.
The hosted LSan positive controls encountered the ptrace restriction and
were skipped.

```sh
pomec build -c -freestanding -freestanding-max-record-fields 2 \
  -o atomics.o examples/freestanding-atomics.pome
go run -buildvcs=false ./tools/kir-audit \
  -machine EM_X86_64 -entry source_fn_0 atomics.o
```

The ELF results cover the tested x86_64 toolchains. Board execution,
interrupt-shared storage and target-specific timing remain separate work.
