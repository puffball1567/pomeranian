# Explicit native struct alignment

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_struct_alignment/main.pome)
imports aligned native types from a sibling module. It checks the target
layout with static assertions and exercises initialization, a by-value
parameter and result, an array member update, and a copy of a nested
aggregate. A separate [C++ implementation](../../internal/cppfrontendtest/testdata/native_struct_alignment/reference.cpp)
checks the same layout and value behavior.

| Layout observation | Both implementations |
| --- | ---: |
| Packet size and alignment | 64 bytes |
| Packet `items` offset | 16 bytes |
| Packet `count` offset | 20 bytes |
| Frame size and alignment | 256 bytes and 64 bytes |
| Frame `packets[1].items[1]` offset | 146 bytes |
| Frame `tail` offset | 192 bytes |
| Aligned empty struct size | 32 bytes |

The hosted and freestanding comparisons printed `42`. The freestanding
objects passed the Linux x86-64 ELF audit at `-O0` and `-O2` and had no
undefined symbols. The hosted `pomec check` and `run` commands passed.
Seven static rejections covered non-power-of-two, negative, noninteger,
empty and runtime arguments, plus requests to weaken a struct or a
member's alignment.

The compiler gate ran in batches over all 245 frontend translation units
and checked 860 reported function-name entries. Kenbi reported full
ownership, bounds and initialization scope over 24 entries in the hosted
translation unit and 26 in the freestanding unit. The reports contained
zero findings.

ASan and UBSan passed at `-O0` and `-O2` for both profiles. Valgrind
reported zero errors and zero bytes in use at exit. The frontend emitted
identical KIR under Valgrind with zero errors and zero bytes in use at exit.
Standalone LeakSanitizer passed at `-O2` outside the ptrace-restricted
sandbox. Seven focused frontend regression groups passed, including the
new alignment tests and existing native signatures, unions, indexed
offsets, and fixed arrays.

## Checker identity

Kenbi `v0.3.3` was rebuilt from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. The executable reported
`kenbi 0.3.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and had SHA-256
`19f3385e1a1b83c758cb673b90b66ff5cb7b8622fe7817bfb336bd3a81b09ea2`.
The local checkout at `2078d87ad657ca7a19150a89e263b3d283c123c7` and its
working-tree changes were reviewed separately. They concern reference
counting, which this layout feature does not use.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStructAlignment(Rejections)?$' -count=1 -timeout=20m
pomec build -c -O 0 -freestanding -kenbi /path/to/kenbi \
  -freestanding-max-array-elements 2 -freestanding-max-record-fields 10 \
  -o /tmp/pomec-alignment.o \
  internal/cppfrontendtest/testdata/native_struct_alignment/main.pome
```
