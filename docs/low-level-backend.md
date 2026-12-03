# Low-level backend architecture

## Objective

The low-level profile is intended to carry Go-authored logic into firmware,
boot code, kernels, drivers, and tightly controlled embedded targets without
claiming that the ordinary Go or Nim runtime is suitable for those layers.
Observable logic must continue to agree with equivalent handwritten Go. The
native artifact must additionally satisfy an explicit target contract.

The planned pipeline is:

```text
Go source plus low-level intrinsic APIs
  -> Go parser, type checker, and semantic audit
  -> target-neutral typed IR
  -> hosted Nim ARC backend, freestanding Nim backend, or direct C backend
  -> target compiler and linker
```

The direct C backend is the final escape hatch for code below the assumptions
of the Nim runtime. Nim remains useful for the hosted and bounded managed
profiles; it is not made a mandatory dependency of reset handlers, interrupt
entry, or the lowest hardware-access layer.

## Source model

Low-level programs remain valid Go. Hardware operations that ordinary Go does
not express directly are exposed as compiler-owned intrinsic packages, for
example typed MMIO loads/stores, memory barriers, target atomics, port I/O, and
explicit raw-memory regions. Their handwritten-Go implementations are host
simulators used by differential tests. A low-level backend recognizes only
the declared intrinsic identities and lowers them to volatile target
operations. A user function with a similar spelling is never treated as an
intrinsic.

ABI and placement properties are build metadata rather than new Go grammar:

- external symbol name and calling convention;
- exact struct layout and alignment;
- linker section and retention policy;
- reset and interrupt entry roles;
- permitted address spaces and device regions.

Every such property must appear in the canonical, hashed build inputs and in
the emitted evidence report.

## Runtime profiles

| Profile | Runtime and memory | Intended layer | Current state |
| --- | --- | --- | --- |
| Hosted | Nim ARC plus KoutenDB ownership | Applications and hosted native libraries | Implemented |
| Bounded managed | ARC plus fixed arena, fixed metadata, allocation freeze, and work bounds | Deterministic embedded logic with a hosted runtime | Implemented in stages E1-E4 |
| Freestanding | No linked Go/Nim runtime, no memory manager, no OS or external libc, external startup, exception-free accepted source | Firmware, kernels, drivers, reset/interrupt code | F2b IR-driven direct-C scalar expressions, locals, and `if`/`else`, F2a typed-IR snapshot, and F1 Nim scalar/fixed-array object implemented; loops, switches, and hardware integration pending |

Target-profile version 2 remains compatible and implicitly means hosted ARC.
Version 3 requires a `runtime` object. The only accepted combinations are:

```json
{
  "model": "hosted",
  "memoryManager": "arc",
  "operatingSystem": "required",
  "libc": "required",
  "startup": "nim",
  "exceptions": "enabled"
}
```

and:

```json
{
  "model": "freestanding",
  "memoryManager": "none",
  "operatingSystem": "none",
  "libc": "none",
  "startup": "external",
  "exceptions": "disabled"
}
```

The parser rejects mixed contracts such as freestanding code that silently
depends on libc. F1 accepts only booleans, fixed-width integers, fixed arrays,
value structs, direct calls, and statically bounded structured control flow.
It rejects managed references, package variables, methods, imports, dynamic
array indexes, and other unsupported runtime failure paths. Fixed-width
division/remainder uses a deterministic zero-divisor trap and preserves Go's
signed minimum divided by `-1`. Fixed-width shifts preserve Go's signed,
wide-count, and negative-count behavior without C shift undefined behavior.
Rejected source cannot fall back to hosted ARC.

F1 invokes Nim with `--mm:none`, `--os:standalone`, `--noMain`, and external
startup. Nim's fixed-value copies require `memcpy` and `memset`; the build emits
artifact-local freestanding implementations and combines them with only the
generated module object. It does not link Nim's system object. ELF inspection
requires one global function `Result` entry, AMD64 relocatable format, no
undefined symbols, and zero mutable data/BSS. It records text, read-only, data,
and BSS section sizes in `nativeFreestandingEvidence`.

The build also emits `freestanding-abi.json` and `freestanding-abi.h`. ABI
manifest version 1 records the target-profile digest and runtime tuple, ELF
format and architecture, external `cdecl` symbol, and exact Go, Nim, and C
fixed-width result type including bit width and signedness. Product branding is
not part of this schema. The generated header is compiled by the Go/Nim
differential host harness and every freestanding sanitizer variant.

F2a additionally emits `freestanding-ir.json`. This versioned,
product-neutral artifact records normalized fixed-width, named, fixed-array,
and value-struct types; function signatures and backend symbols; typed source
operations; and the ABI entry symbol. Its SHA-256 digest and counts are stored
in `profile.json`, and the build rejects disagreement between the IR and ABI
entry symbols. The current Nim emitter still consumes the checked Go AST. F2b
uses the executable expression, local-statement, and conditional portions
directly for its narrow direct-C backend; loop and switch portions of the
broader snapshot remain inspection-only.

F2b accepts functions over bool, signed/unsigned 8/16/32/64-bit integers, and named
forms when each body contains local `var`/`:=` declarations, single-target
assignments, nested `if`/`else`, and one final top-level return. Expressions
may contain constants, parameters and locals,
unary/binary operations, explicit conversions, and direct calls.
Boolean expressions include logical not, short-circuit `&&`/`||`, equality,
and ordered comparisons over signed/unsigned operands. The external bool ABI is the
stable byte representation `uint8_t`.
Signed addition, subtraction, multiplication, unary signs, complement, and
signed/unsigned conversions execute through unsigned bit arithmetic and
explicit range-safe signed reconstruction, avoiding C signed-overflow undefined
behavior while preserving Go wrapping results.
Signed division/remainder also operates on unsigned magnitudes, preserving
negative remainder signs and the minimum-value divided by `-1`; unsigned forms
share the same zero-divisor trap. The generated Nim freestanding path uses the
same observable success and failure rules.
Shift expressions use unsigned bit patterns for left shifts and reconstruct
signed arithmetic right shifts explicitly. Counts at or above the value width
produce Go's zero/sign-filled result, while negative signed counts trap.
`BackendDirectC` decodes `freestanding-ir.json`, emits `generated.c`, and
compiles a relocatable object without invoking Nim. Both source artifacts are
digest-bound in `profile.json`. Source `else if` chains normalize to the existing
nested false-path representation. Identifier parallel assignment without
discard also normalizes to the existing scalar rules (adapter/emitter evidence,
not an expanded native Direct-C matrix). `if` initializers, returns inside
branches, loops, switches, and scalar `discard` remain rejected rather
than translated approximately or sent through the Nim backend.

### K1: KIR and Direct-C++ scalar functions — implemented

The public `kir` package defines KIR version 1, validates its symbol, type,
scope, call, intrinsic, and control-flow invariants, and emits deterministic
JSON with a SHA-256 summary. The current checked freestanding input lowers into
this representation before `BackendDirectCPP` emits `generated.cpp`. The C++20
backend preserves Go fixed-width wrapping, division/remainder, conversion, and
shift results, emits the external entry with `extern "C"`, and compiles without
Go or Nim runtime support.

KIR also carries portable `any` type parameters. The same checked generic
function emits as Go generics and a native C++ function template. C++-specific
operations are catalogued intrinsics: `kir.cpp.move` currently emits
`std::move` in C++ and a checked identity fallback in Go. The module records
both resolutions, and an undeclared or altered intrinsic contract is rejected.
The KIR ownership pass automatically records value, read-only borrow, mutable
borrow, or consume for each parameter. C++ lowers these to values, `const T&`,
`T&`, or callee-owned moved values and relies on RAII for destruction; no
manual memory operation is exposed to Kinmokusei source. Data-flow validation
rejects borrowed consumption, use after consume, mutable-borrow temporaries,
and conflicting aliases. K2a adds concrete move-only scalar owners through the
KIR API, requiring explicit hosted memory metadata. This does not expand the
freestanding source adapter or permit a heap on strict targets. Managed
aggregates and their bounded freestanding allocation remain a later phase.
See [kir.md](kir.md) for the schema boundary.

`memoryManager=none` means that generated object lifetime cannot depend on an
automatic Go or Nim memory manager. The profile's fixed-arena capacity remains
available to a later freestanding phase only as an explicit, bounded region;
using it must be visible in typed IR and cannot create an ARC-managed value.

## Freestanding implementation gates

1. Emit a heap-free, ARC-free, exception-free scalar and fixed-array core.
   Implemented as F1 for Linux AMD64 relocatable C objects, including
   handwritten-Go/result equality, rejection tests, symbol inspection,
   Valgrind, ASan, and UBSan. Standalone LSan currently records a `ptrace`
   environment skip rather than a leak-free result.
2. Introduce the typed IR and prove identical hosted-Nim output for the
   existing differential fixture set. F2a implements and digest-binds the
   typed snapshot for the current freestanding fixture. F2b directly consumes
   its scalar-expression, local-statement, and conditional subset for C;
   IR-driven Nim and direct-C loops and switches remain pending.
3. Emit exact C ABI/layout/extern contracts with compile-time layout checks.
   Versioned scalar entry manifest/header implemented; aggregate layout and
   target placement remain.
4. Add typed volatile MMIO and memory-barrier intrinsics with a host simulator.
5. Add section, reset-entry, and interrupt-ABI metadata.
6. Add explicit raw pointers and fixed memory regions whose ownership cannot be
   confused with ARC objects.
7. Support target startup objects, linker scripts, cross-compilers, and final
   ELF/map-file memory evidence.
8. Run QEMU and hardware tests, including interrupt and fault paths.

No phase is promoted from pending until it has a handwritten Go oracle,
generated-result equality where host execution is meaningful, compile-time
rejection tests, and the applicable ASan, standalone LSan, UBSan, and Valgrind
checks. Runtime-free artifacts additionally require symbol/import inspection
showing that forbidden runtime, allocation, exception, OS, and libc symbols are
absent. Device timing and stack claims require target-produced evidence; Linux
host measurements are not substituted for them.
