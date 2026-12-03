# Nested string array storage

The C++ emitter groups nested `concat` expressions with fixed string
array elements into one result construction. It evaluates operands once
in source order, including zero-length operands. Fixed and owning
`flat` results can move strings or fixed string arrays from private
staged rows. Flattening visits rows in order and copies elements from
borrowed rows, preserving independent result storage.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/nested_string_move.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/nested_string_move_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 12 stdout lines (439 bytes) matched. Producers ran once in order, including the empty producer. The fixture covers nested concatenation, fixed and owning flattening, two levels of flattening, and changing a flattened copy while preserving its source. |
| Generated C++ | The fixture emitted two concat builders with five private move sites, three fixed flattening move sites, one owning flattening move range, and one borrowed flattening input. The comparison build and updated build emitted identical KIR. |
| Kenbi | The frontend gate applied file-wide ownership, bounds and initialization checks to 235 translation units and 804 reported function-name entries. The updated output had the same checks for 81 entries. All six modeled memory functions in the updated output verified, with zero Red and zero unsafe vouches. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed without ptrace. Program stderr was empty in all modes. |
| CLI | `pomec emit`, `check`, `build`, `run` and `fmt` passed. The standalone executable and `pomec run` produced the reference stdout. Formatting preserved KIR byte for byte. |
| Frontend regressions | All 72 selected top-level tests passed, covering array reads, concat, spread, flat, flatMap and the Kenbi gate. LSan subtests skipped under ptrace. The source compiler, CLI, Kenbi gate and coverage catalog package tests also passed. |
| KIR regressions | Sixteen focused tests passed. The wider KIR package run reported a failure in `TestCallbackStorageExecutionAndIdentity`, also reproduced with the baseline overlay, and reached the default ten-minute timeout. |

| Clang optimization | Baseline allocations | Updated allocations | Baseline bytes | Updated bytes |
| --- | ---: | ---: | ---: | ---: |
| `-O0` | 76 | 56 | 79,439 | 78,820 |
| `-O2` | 76 | 56 | 79,439 | 78,820 |

Valgrind counted allocations over a single fixture execution, including
runtime initialization. All four runs reported zero live bytes and zero
errors. These counts describe heap activity for the fixture.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release-mode binary came
from `836c0de9053590dc27fdf676a902d96514320cef`, the same checker revision
as the [flat string concatenation verification](fixed-concat-move.md).
Its SHA-256 was
`2c823e6018a321bf683c32ea9e764a46a74089fd250c8173edd85b5af3fd9969`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NestedStringMove|FixedConcatMove|ConcatFusion|ArrayReads|Kenbi)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./kir -count=1 \
  -run '^Test(CPPConcatFusion|CPPDynamicConcat|MixedConcat|ArrayConcat|ArrayFlat|DynamicArrayFlat|CPPArrayRead|DynamicFlatMap|DynamicConcatOwnership)'
```

Both comparison builds used the same frontend, checker, source and C++
flags. A temporary Go overlay limited grouping to scalar and direct
string elements, limited fixed concat moves to direct string elements,
and restored copy-only flattening.
Kenbi checked both generated C++ files before compilation.

```sh
for source in baseline.cpp generated.cpp; do
  for level in 0 2; do
    binary="${source%.cpp}-O${level}"
    clang++ -std=c++20 -Wall -Wextra -Werror -gdwarf-4 -fno-pie -no-pie \
      "-O${level}" "$source" -o "$binary"
    valgrind --error-exitcode=99 --leak-check=full --show-leak-kinds=all \
      --errors-for-leak-kinds=all "./$binary"
  done
done
```

The frontend checks used a temporary test overlay with a 25-minute
checker deadline. The standalone leak check compiled Kenbi-checked CLI
output with `clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie
-fsanitize=leak` and ran with `LSAN_OPTIONS=exitcode=23` without ptrace.
