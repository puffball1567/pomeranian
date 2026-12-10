# Source package verification

Profile: hosted Linux x86_64 with Go 1.26.10, Clang 14.0.0 and libstdc++.
The Kenbi 0.3.0 release build used Nim 2.2.10 and committed revision
`e784586001b9b8266d3b896dcde129c0519e4a45`, the existing verified revision.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `ec710058726c56a813b603aa934874980a97e596704da6445df451c84c061c95` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

The static positive controls passed before compiling the updated frontend.
Kenbi reported file-wide ownership, bounds and initialization scope for 239
translation units and 818 function-name entries, with zero Red results and
zero unsafe vouches.

A local Git source package published `v1.2.0`, `v1.3.0` and `v2.0.0`. A
consumer imported its public function by name. The package entry imported a
relative helper, and `pomec deps` reported the helper's installed path.

- An install with `^1.2.0` selected 1.2.0 before the later releases were
  published. A second project restored 1.2.0 from the unchanged lock after the
  later tags appeared. Both returned `42`.
- `update` selected 1.3.0 within the saved range. The updated executable
  returned `63`. Both outputs matched an independently written C++ reference.
- The generated updated program passed ASan and UBSan with no diagnostics.
  ASan leak detection was disabled. Full Valgrind 3.18.1 reported zero errors
  and zero bytes in use at exit.
- An updated package whose relative import tried to leave its snapshot failed
  checking. `uninstall` removed the lock entry and its source snapshot. The
  following install restored no dependencies, and the old import failed.
- Focused Go tests cover tag selection, annotated tags, checksum rejection and
  repair, and the guard between frontend reads and package removal.
- The compiler command and workflow command regression matrices passed with
  the updated frontend.

See [source packages](../source-packages.md) for the public commands and
configuration.
