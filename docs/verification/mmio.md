# Fixed-address MMIO verification

Verified on 2026-12-06 under Linux x86_64 with Clang 14.0.0, Go 1.26.10
and Valgrind Memcheck 3.18.1.

The selected Kenbi checkout matched the existing verified revision,
`9de7dfb22eed1777076e42e82f651ec46b91fd25`, with no local edits. The release
build reported `kenbi 0.3.1 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.

| Component | SHA-256 |
| --- | --- |
| Kenbi release executable | `1c08872d90dcb8e7f7bf325df65f9a288f15b3600eda770332bc962bc0380eea` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

Before compilation, the frontend's Kenbi gate passed its positive control and
checked 242 translation units for ownership, bounds and initialization.
Configured Kenbi reported `source-mmio-registers.c.v1` for the generated C
definitions. At both `-O0` and `-O2`, it verified one 32-bit read and one 32-bit
constant write conditional on `example.device`. The configured probe for the
same volatile accesses in C++ returned `UNSUPPORTED_EFFECT_MODEL` and
`UNSUPPORTED_PROTOCOL_MODEL`.

| Check | Result |
| --- | --- |
| Linux x86_64 relocatable ELF audit at `-O0` and `-O2` | No unresolved symbols or writable static data |
| All supported widths | The 8-, 16-, 32- and 64-bit reads and runtime-value writes each passed configured Kenbi and object compilation against unrestricted read-write registers |
| [Handwritten C++](../../examples/freestanding-mmio/reference.cpp) comparison | Return value and register contents matched for status values 0, 42 and `UINT32_MAX` at both optimization levels |
| ASan and UBSan | No diagnostics in the C++ test harness linked against the audited `-O2` object |
| Valgrind Memcheck | 0 errors and 0 bytes in 0 blocks at exit for the linked `-O2` test |
| LSan | The runtime reported a ptrace restriction. Valgrind supplied the leak check |

The configured checks rejected the wrong access width, reads from a write-only
register, writes to a read-only register, unmapped addresses, reserved-bit
violations and writes whose reserved bits could not be determined. Missing
register maps, unknown assumptions and direct emission also failed. These
failures left an existing object unchanged. The rejection cases only invoked
the compiler driver. The runtime test used an anonymous mapping with
`MAP_FIXED_NOREPLACE` and confirmed its address before accessing it. The tested
registers model RAM. Physical devices, cross-target builds and bus ordering
remain unverified. [Linux `mmap(2)`](https://man7.org/linux/man-pages/man2/mmap.2.html)

Run the workflow from the repository root with a checked compiler bundle.

```sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/verify-workflow-commands.py \
  --driver build/pomeranian/pomec --kenbi /path/to/kenbi \
  --report workflow.json
```

The JSON report records the test inputs, tool hashes and results under
`freestandingMMIO`.
