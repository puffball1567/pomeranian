# Changelog

## 0.1.1

- Use `.pome` for new projects, command help and the quickstart example.
  Existing `.kirsrc` files can import and be imported by `.pome` files.
- Reject native or emitted artifact destinations reserved for Pomeranian source.

## 0.1.0

Initial experimental Pomeranian source-language release. The release build
identifies itself as `0.1.0`.

- Independent TS-like source frontend, KIR validation and C++20 generation.
- Apache-2.0 for Pomeranian and additional permission to distribute generated
  C++ sources, headers and binaries under terms of your choice.
- Floating rounding, sign and adjacent-value operations can be evaluated in
  module constants and in integer-valued fixed array lengths.
- Typed control flow, functions, records, classes, selected generics, collections
  and source modules, within the documented capability profiles.
- Local arrows infer their return type from their expression or block body,
  including branches, destructured parameters and checked captures.
- Local arrows can omit parameter types when the enclosing callable signature
  or array algorithm supplies them. An immediate call can supply the types
  from its arguments. Single-parameter arrows can use `x => ...`.
- The expected type of an immediate call can guide checking its arrow result,
  including narrow literals, empty collections and returned callables.
- A known callback signature also checks unannotated arrow results when the
  arrow explicitly types all of its parameters.
- Array algorithms supply more result context to inline arrows. A typed map
  result supplies its element type, folds use the accumulator type, and
  `forEach` and Box payload transformations use their declared result rules.
- A typed `flatMap` destination supplies the inline arrow's chunk type or
  literal element type, including empty chunks and conditional or block returns
  of different lengths.
- `flatMap` blocks on owning inputs can combine fixed and owning chunks with
  the same element type, including captured arrays and checked function results.
- Conditional `flatMap` returns can combine compatible fixed and owning
  chunks, including nested conditions and empty literal branches.
- Fixed-input `flatMap` with a typed owning result supports the same inferred
  chunk joins and appends one chunk at a time. Equal fixed chunks keep their
  shape and the final result can exceed 4,096 elements.
- Fixed-input `flatMap` can stream chunks from resolved named, generic and
  borrowed method callbacks into an owning result. When both extents are
  fixed, the result reserves its exact element count.
- An owning `flatMap` result can take over the first nonempty owning chunk's
  storage. Later chunks move their elements into the result. This applies to
  fixed inputs, owning arrays and arrays of Box values.
- Inferred `flatMap` returns use the destination element type in spread
  literals and `concat` segments. Fixed chunks preserve their shape within
  the fixed storage budget, and larger concatenations become owning chunks.
- The same inference reaches nested `concat` calls, conditional operands
  and builtin `.concat(...)` method chains.
- Plain array literals in inferred `flatMap` returns use owning chunks
  when an `Array<T>` destination would otherwise exceed the fixed storage
  or nesting limits.
- An unannotated `flatMap` result can join differently sized chunks with
  the same element type. Empty returns can learn their element type from
  another conditional branch or block return.
- Number-only literals in unannotated `flatMap` returns use the common
  numeric element type established by other checked chunks, with ordinary
  range and element checks.
- Plain `flatMap` chunks can mix number literals and computed values of a
  common numeric type. The computed values supply the literal width across
  conditional branches and block returns.
- In unannotated `flatMap` callbacks, typed spread sources supply the
  numeric element type to adjacent literal segments and other returns.
  Fixed chunks use owning storage when they exceed the fixed limit.
- The same inference reaches numeric literals inside nested inline spreads.
  Empty pieces take their element type from another piece of the chunk.
- Builtin `concat(...)` in unannotated `flatMap` callbacks infers numeric
  literals across operands and sibling returns, including nested
  concatenations, conditional operands and spreads.
- Builtin array `.concat(...)` supports the same inference across literal
  receivers and mixed call chains in unannotated `flatMap` callbacks.
- Conditional array receivers of `.concat(...)` in `flatMap` infer a shared
  element type, including empty branches, and evaluate only the selected
  branch.
- Inferred `flatMap` callbacks can obtain the type of an entirely empty
  concatenation from a later operand or another return, including string
  and boolean results.
- Fixed `[0]T` chunks preserve their shape when joined with inferred
  empty chunks in conditional and block `flatMap` callbacks.
- The C++ emitter combines nested array concatenations of builtin scalar
  and string elements to avoid intermediate arrays.
- Fixed string concatenation moves the strings from private operands into
  the result while preserving borrowed inputs and ordered snapshots.
- Nested concatenations of fixed string arrays can share one result
  construction. Fixed and owning flattening move string values from
  private rows and keep borrowed rows intact.
- Generated C++ record equality is available only for recursively
  comparable fields, including when specializations share a field layout.
- Generated `comparable` templates use the same recursive value rules,
  including for fixed arrays and complex values.
- C++ templates for `integer`, `signedInteger` and `unsignedInteger`
  accept the exact-width Pomeranian integer types. Number, ordering and
  value comparison share the same integer type rules.
- Checked division and unary integer operations, midpoint, GCD and LCM
  can initialize module constants and determine fixed array shapes.
- Checked bit ceiling, integer alignment and checked or saturating
  integer conversion also work in constant expressions. Checked
  conversion folds both integer and floating-point inputs.
- Map `filter` and `partition` infer arrow parameter types and can specialize
  named generic predicates using their value and key types.
- `value as T` syntax for explicit numeric conversions, with the same
  fixed-width behavior as `T(value)`.
- Automatic ownership/cleanup and selected C++ library binding contracts.
- Canonical `pomec` and `pomeranian-bindings` commands with version output.
- `pomec build` for checked hosted native executables, with include/link options,
  cancellation cleanup and preservation of an existing output on failed checks
  or compilation.
- `pomec run` for temporary checked builds, standard-stream and argument
  forwarding, program exit-status propagation and optional execution deadlines.
- Built-in `std/console` with typed `print`, `println`, `log`, `warn` and
  `error` output to the standard streams. Direct calls accept mixed string,
  boolean and numeric values.
- Hosted `main(): void` entrypoints and explicit stdout and stderr flushing
  through `std/console`.
- Checked `std/console` input with `readByte()` and byte-limited `readLine()`.
- Bulk binary console I/O with owning `Array<uint8>` inputs and results.
- Bounded whole-stdin reads into an owning string or byte array with
  `std/console.readAllText` and `readAllBytes`.
- Explicit version-1 project JSON for build/run entrypoints, native paths,
  tools, owner-pool capacity and deadlines, with CLI overrides and rejected
  ambiguous or unsupported settings.
- `pomec check` for Kenbi-gated hosted program/library syntax checking without
  linking or execution; `pomec emit` for atomic C++/KIR/native/C ABI header output.
- `pomec doctor`, `init`, `test`, `fmt`, `bindings` and `deps` for project setup,
  checked tests, source formatting and C++ integration.
- Kenbi-gated ELF objects with `pomec build -c` and host assembly with
  `pomec emit -emit asm`.
- Source Kenbi contracts use standalone `// @...` comments on functions,
  blocks, assignments or native imports, according to the contract.
- Source `@invariant` on private nongeneric functions, including calls that
  omit trailing default arguments. Kenbi checks supplied and default values.
- Source `// @preserves` and `// @invalidates` for Array storage contracts,
  with reference-validity checks required by either annotation.
- Explicit `// @spatial` and `// @initcheck` source markers, project and CLI
  checks for the mandatory bounds and initialization analyses.
- Source `// @counted_by(pointer: count)` on verified C++ imports of
  read-only fixed arrays. Kenbi checks the frozen adapter against the
  element-count argument passed by the generated wrapper.
- Source `// @unique(pointer)` on verified C++ imports of read-only fixed
  arrays, including combined bounds and exclusivity contracts.
- Mandatory Kenbi verification before publishing C++, KIR or headers, and
  explicit rejection of nonzero Kenbi Red counts across compiling commands.
- Required lock, tagged-union and reference checks on request from source
  annotations, project settings or `-kenbi-checks`. Reference checking
  requires a Kenbi binary with the corresponding analysis axis.
- Tool-independent command help and the `pomec version` alias.
- Checked source bootstrap producing a matching frontend/CLI bundle and a
  relative-path SHA-256 build inventory.
- Local deterministic source candidates tied to the recorded build and complete
  native smoke matrix, with checksum and evidence sidecars.

Support limits and compatibility policy are listed in
[the v0.1 scope](docs/release-v0.1.md).
