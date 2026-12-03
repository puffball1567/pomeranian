# UTF-8 replacement verification

Run date 2026-11-11.

`replaceUtf8` replaces the first exact match. `replaceAllUtf8` replaces all
non-overlapping matches in the original input. Empty needles select the
initial scalar boundary or every scalar boundary, respectively. Replacement
text is literal. Every operand must contain valid UTF-8, including when
the needle has no match. Successful results own their output bytes.
[API reference](../cpp-text-utf8.md)

The compiler stages text, needle and replacement from left to right.
It snapshots earlier strings when a later operand can affect their storage.
The runtime validates all operands, counts matches and checks the exact
output size before reserving capacity. The output must fit both native string
capacity and the language's int64 length bound. A checked failure returns
`{ok:false,value:""}`. Valid nonempty needles use the same replacement
builder as the byte-string operations.

The handwritten Go comparison uses `utf8.ValidString`, `strings.Replace`
and `strings.ReplaceAll`. It checks every output byte and success flag
through methods and typed `std/text` function values. The matrix enumerates
every two-byte value independently as text, needle and replacement, and
covers malformed multibyte forms, NUL, exact matches, overlapping candidates,
empty needles, deletion, expansion, dollar signs and long strings.

The size checker has a separate arithmetic comparison using Go's
`math/big`. It covers zero, signed-limit and unsigned-limit values for
input size, needle size, replacement size, match count and capacity.
Synthetic capacities exercise overflow rejection through integer
arithmetic. The test allocates only its small input and output streams.

The evaluation trace observes first-match, all-match and discarded calls.
The executable example checks automatic output ownership after input
reassignment, scalar-boundary insertion and malformed replacement text.
[Example](../../examples/text-utf8-replace.kirsrc)

Run the focused suite using a source-current Kenbi executable.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TextUTF8(Replace.*|Split|SplitRejections|Transport)|StringReplace.*)$' \
  -count=1 -v -timeout=25m
```

## Generated programs

Both source surfaces matched the Go model on **210,058 replacement rows**.
Clang O0 and O2 with UBSan, GCC with UBSan, ASan/UBSan and full Valgrind
passed. Every status flag and output byte was compared.

All **32,768 size cases** matched arbitrary-precision Go arithmetic in the
same five native modes. The evaluation trace matched **123123123**, with
first-match and all-match output lengths of **9** and **8** bytes. The
CLI example returned **42** in both Clang UBSan builds, ASan/UBSan and
full Valgrind.

## Compiler and regression checks

The focused native batch passed in **628.257s**. Kenbi's ownership,
bounds and initialization positive controls passed before compilation.
All **171 translation units** and **558 reported function-name entries**
had file-wide scope on the three axes, zero findings and zero unsafe
vouches.

ASan/UBSan and full Valgrind each passed **14 compiler graphs**, including
two valid module graphs and 12 normal source rejections. Generated KIR,
diagnostics and exit status matched the ordinary compiler. The ASan group
took **235.70s**, including the instrumented compiler build. Full Valgrind
took **18.94s** and treated all leak kinds as errors.

The byte-replacement and source-shadowing regressions each matched Go on
203 inputs under Clang O0/O2 with UBSan. Their arity, type and evaluation
checks passed. The UTF-8 split regression matched **74,927 rows** in five
native modes. Split rejections and KIR transport passed. Three LSan groups
were skipped after independent controls reported ptrace incompatibility.

KIR text, byte-order and byte-replacement contracts passed in **0.035s**.
Coverage reporting, source compiler and source CLI tests passed.
Scoped Go vet passed for KIR and those three packages.

## Inventory

The source plan contains **48 usable goals**, including two complete and
46 partial. The selected C++ low-level correspondence has **six complete,
22 partial and nine pending** goals. The managed inventory has 18 partial
families. The standard text module exports **34 functions**, and the
collection tables contain **43 string method spellings**.
[Source plan](../cpp-source-progress.md) · [Correspondence](../cpp-hakuryu-correspondence.md)

## Provenance

The Linux amd64 run used Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and
Go 1.26.10. The checker was built from 21 current Kenbi files at revision
`ff75a5db81d1badb37a546f8efb104499653bb28`. Their contents matched
the local checkout. The ordinary frontend snapshot matched all 305 C++
source and header files and the Clang executable hash.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Checker executable | `3580eb3ecb31223dd0b9d9ce473d69a8afb51ddf0c52a542f145de703d9b2e69` |
| Frontend source inventory | `37861d2cbcf9ea9381db2b768faa0397669edd14a2c249eba4f0af047544cb70` |
| Ordinary frontend executable | `08926b87a52d64ec29e0f3dca34522faa99ce90f62c2ba481f7798fcb705903b` |
| UTF-8 replacement backend inventory | `5f5a7b677c17e4d81033d6c57d72cf8fc5368a42cb4d33cf8f30435aa30b8dd3` |

## Temporary files

The run removed 3,222 task-owned files totaling 254,425,181 bytes, including
the checker build, frontend snapshot, Go cache and logs. Test helpers
cleaned their generated native programs and per-test directories.
