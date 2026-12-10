# String keys during Map reads

`mapGet`, `mapHas` and `mapDelete` can read an owning string key without
copying it into another string solely to stage the operation. Stable variables
and owner-free record field paths qualify. The internal const reference lasts
only through lookup or erasure and never escapes to source code.

Calls, checked/indexed reads, conditional results, unknown operations and
owner-bearing record projections retain value staging. A temporary key keeps
its own storage. This intentionally uses the same conservative stable-path
proof as array reads, rather than inferring reference lifetime from an
arbitrary C++ expression. Key insertion/update staging remains unchanged.

Arguments still evaluate once in source order. Receiver snapshots retain their
existing effect checks: an unknown later key computation can require a copy
of the receiver before it runs. Lookup values and modified Maps remain
independent owning results; no key, value, iterator or reference into a Map is
exposed. Empty strings, embedded NUL and UTF-8 retain ordinary byte semantics.

Long string keys can otherwise add one allocator call per staged read key.
The allocation probe compares generated code with the previous key-staging
declaration restored, keeping all source operations identical. Both programs
must return the handwritten-Go result and pass full Valgrind. Allocation
savings depend on key sizes, compiler optimization and the standard library;
they are not a general throughput or worst-case-time claim. See the
[executed verification](koichiro-compiler-verification.md) for measured results.
