# Kenbi v0.3.3 release verification

The verified Kenbi release tag is `v0.3.3`. The annotated tag resolves to
commit `448aa9dfc8227cbf3736f71949ee596a72b0576f`, with source tree
`a48e91404df1562428552afeabaf4315cd433abd`. That tree is identical to the
previously verified checkout at `f9e919fd42f8512a11570e0d02c0f48d97c6220a`.
[Previous verification](../cpp-native-structs.md#compound-member-assignment-verification)

The release binary was built with Nim 2.2.10. It reported
`kenbi 0.3.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and had SHA-256
`7f3ed10b91ccda83e81632edf6b62c77234f0a4c57d8d067e0d56e04230f5ae8`.
Ubuntu x86_64 was used for the builds and runtime comparisons.

| Check | Result |
| --- | --- |
| Checker release regression | Kenbi reported exactly four expected `COUNT_LEAK` diagnostics in its retained-borrow regression. |
| Compiler frontend | Ownership, bounds and initialization passed for all 245 translation units and 851 reported function-name entries. The shared gate ran in batches with zero Red findings or unsafe vouches. |
| Public commands | The quickstart, source-module and native string-array examples passed. The command matrix passed six input rejections and ten Red rejections. |
| Report rejection | Emit, build and check rejected missing reports and reports carrying unsafe vouches. Previous artifacts were preserved. |
| Native imports | The counted-buffer comparison with handwritten C++ passed, including ASan/UBSan and full Valgrind runs. Nine native-import rejection cases passed. |

Setup resolves an explicitly selected Kenbi executable or the one on PATH. The
bootstrap records the binary digest. The Go checks workflow exercises the
checker protocol with its test doubles. The native verification above used
the release binary explicitly.

```sh
python3 scripts/verify-compiler-commands.py \
  --driver /path/to/pomec --bindings /path/to/pomeranian-bindings \
  --kenbi /path/to/kenbi --report /tmp/pomeranian-kenbi-commands.json
python3 scripts/verify-kenbi-counted-import.py \
  --driver /path/to/pomec --kenbi /path/to/kenbi \
  --report /tmp/pomeranian-kenbi-imports.json
```
