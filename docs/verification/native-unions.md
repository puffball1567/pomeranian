# Native union verification

Verified on 2026-12-06 with Linux x86_64, Go 1.26.10, Clang 14.0.0 and
Valgrind Memcheck 3.18.1.

The clean Kenbi checkout matched the previous baseline at
`9de7dfb22eed1777076e42e82f651ec46b91fd25`. The release build used Nim 2.2.10
and reported `kenbi 0.3.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.

| Component | SHA-256 |
| --- | --- |
| Kenbi release executable | `82b5bdf3053af84e6f8bec38af46e201fe6bf96b122f06ca152c60f0f4afc84b` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Kenbi accepted the 244 frontend translation units before compilation and
checked generated C++ for ownership, bounds and initialization. KIR separately
verifies which member is active in a local native union. The public workflow
rejected inactive-member reads, reads after incompatible branch outcomes,
multiple-member initialization and writes to immutable locals. Failed
builds preserved the previously published object.

| Check | Result |
| --- | --- |
| Handwritten C++ parity at `-O0` and `-O2` | The initialized member, member assignment and result agreed. The emitted type contained exactly the two named C++ members. |
| Native layout | C++ static assertions matched the size and alignment of the emitted and handwritten unions. |
| Linux x86_64 ELF | The `-O0` object passed the relocation, dependency and writable static storage audit. Both optimization levels had zero unresolved symbols. |
| ASan and UBSan at `-O0` and `-O2` | No diagnostics. |
| Valgrind Memcheck at `-O0` and `-O2` | 0 errors and 0 bytes in use at exit. |
| LSan | The runtime reported a ptrace restriction. Valgrind supplied the leak check. |

The matrix covers local scalar union storage and named accesses. Native type
import and public union ABI require separate evidence.

```sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/verify-workflow-commands.py \
  --driver build/pomeranian/pomec --kenbi /path/to/kenbi \
  --report workflow.json
```

The JSON report records the fixture and tool identities and the results
under `freestandingNativeUnions`.

## Initialization forms

The initialization regression was verified on 2026-12-06 with the same
Kenbi revision, Clang and libclang versions. The rebuilt Kenbi executable had
SHA-256 `a5e52f74ee812081b99efaac803ccc801b91205630a55836a9d20ee395967c14`.
The checker accepted all 244 frontend translation units before compilation.

The fixture puts `timestamp` before `errorCode` to distinguish declaration
order from alphabetical order. At `-O0` and `-O2`, the handwritten C++20
reference and Pomeranian agreed on named initialization, first assignment
after an uninitialized declaration, the active member after empty braces,
and native size and alignment. Separate C++20 compile-time checks confirmed
the empty-brace result under Clang 14.0.0 and GCC 11.4.0.

Clang can emit a `memset` call for aggregate zero initialization in an
unoptimized freestanding object. The generated code uses a scalar
assignment to the first declared member. Both tested optimization levels
had zero unresolved symbols. The `-O0` object also passed the ELF audit.

The workflow rejected reads before the first member assignment and reads of
the inactive member after empty braces. Rejected builds preserved the
published object. ASan and UBSan reported no diagnostics. Valgrind at both
optimization levels reported zero errors and zero bytes in use at exit.
The LSan runtime reported a ptrace restriction.
