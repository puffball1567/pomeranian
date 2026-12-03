# Kenbi annotation coverage

The inventory follows the 52 C and C++ directive names registered by Kenbi
0.2.0 at `bd1ad94dd04fb36040f0a51c336e8973f1047858`. Each row tracks a
separate annotation name and the Pomeranian surface it applies to.

**51 of 52** directives (98.1%) have a verified use directly in Pomeranian
source. The remaining directive has a planned placement. A `Source` row may
support specific types or declaration shapes. The number measures direct syntax
with an exercised path through the checker, independent of C++ language
coverage and performance.

## Integration order

1. Connect the analysis markers and contracts that fit existing source types.
   Extend checked bounds and reference contracts at native interfaces next,
   including exclusivity and the provenance of returned references.
2. Connect resource, nullability, locking and union annotations as their
   corresponding pointer, allocation, synchronization and layout operations
   become available through typed bindings or source.
3. Connect configured profiles and control-transfer annotations at their
   actual lexical or native boundaries. A verification-required build
   continues to reject Kenbi safety vouches. Manual regions need positive
   verification of their configured contract.

To mark a row `Source`, verify the annotation reaches its intended C++ target
with generated names, test the accepted form and a rejected case, and
require the proper Kenbi check before native compilation. For an optimization
based on a contract, measure the generated code and compare behavior with
handwritten C++ on the same workload.

## Directive inventory

| Directive | Direct source | Covered use or intended placement |
| --- | --- | --- |
| `@acquires` | Source | A native helper that hands the caller a held POSIX mutex reached through a record parameter. |
| `@adopts` | Source | A fresh `Box<T>` handed to `Array<Box<T>>.push`, with Kenbi checking the native hand-off and rejecting a second release. |
| `@allocator` | Source | Compiler-owned `new`/`delete` family for a local hosted `Box<T>` initialized with `box(...)`. |
| `@arena` | Source | A local numeric Array literal, with a compiler-owned construction arena and verified release. |
| `@arena_alloc` | Source | A local numeric Array literal using a concrete slot allocator whose native result borrows from the construction arena. |
| `@borrows` | Source | Task, channel and shared/weak handle parameters. Native adapters have a separate read-only buffer profile. |
| `@calls` | Source | Finite target sets for local callbacks initialized and reassigned with direct named functions. |
| `@contract` | Source | Named contracts combining Box parameter moves and owned results on private source functions. |
| `@contracts_for` | Source | A version and required C++ definitions on a named Box ownership contract. |
| `@copy` | Source | Independent `Box<T>` copy at a single local declaration, with Kenbi coverage of the generated allocation and adoption. |
| `@counted_by` | Source | Pointer and length paired on a verified `import cpp` with one read-only fixed scalar buffer. |
| `@distinct` | Source | A private native helper shown to receive two different local scalar objects through read-only pointers. |
| `@drains` | Source | A verified native adapter whose loop saves the next link and releases every reached node. |
| `@escapes` | Source | A fresh Box initializer with a checked native output pointer and receiving RAII owner. |
| `@frees` | Source | Automatic scope-exit release of consumed hosted Box parameters with a checked C++ release contract. |
| `@goto_backward` | Source | One top-level `while` per function with a reachable back edge and no loop-targeting `break` or `continue`. |
| `@goto_finally` | Source | An indexed insertion of a fresh Box, with a checked native cleanup label for the rejected insertion. |
| `@goto_noreturn` | Source | A standalone `assert(...)` or `trap()` with a compiler-owned native terminal label. |
| `@guarded_by` | Source | A scalar field of a local native struct tied to a sibling POSIX mutex in a verified C++ adapter. |
| `@initcheck` | Source | Named functions, lexical blocks and explicit project or CLI requests. Initialization checking is already mandatory. |
| `@invalidates` | Source | Storage managed by a mutably borrowed Array parameter. |
| `@invariant` | Source | Fixed-width integer parameter lower bounds, orders and equality. |
| `@kenbi` | Source | Verification of named functions, lexical blocks and supported native adapter imports. |
| `@list` | Source | A local self-linked node type in a verified C++ import paired with `@drains`. |
| `@llm` | Source | A review note on a named source function, surfaced as a matching Kenbi `LLM_REVIEW` advisory. |
| `@lock_class` | Source | Two named local POSIX mutexes assigned distinct classes in a verified C++ adapter. |
| `@lock_order` | Source | The required acquisition order of those two mutex classes, checked with a reversed-order static control. |
| `@longjmps` | Source | A private native helper that jumps to a landing in the verified C++ adapter. |
| `@longjmps_to` | Source | The helper's native `std::jmp_buf&` parameter, tied to the adapter's local `setjmp` landing. |
| `@maintains` | Source | Assignment that preserves a supported integer parameter invariant. |
| `@mem` | Source | Checked heap allocation for a named `Box<T>` declaration initialized by `box(...)`. |
| `@move` | Source | Explicit transfer of a named `Box<T>` to a different local binding or assignment destination. |
| `@moves` | Source | Checked transfer into a private source function's `Box<T>` parameter with Kenbi verification of the emitted C++ contract. |
| `@must_use` | Source | Non-void named functions and their generated default-argument calls. |
| `@nonnull` | Source | Verified `import cpp` input backed by a nonempty fixed buffer. Kenbi receives the marker on the generated pointer declaration. |
| `@nothrow` | Source | Source-error effect and generated C++ exception specification. |
| `@nullable` | Source | Verified `import cpp` with a checked nullable result under `@returns_into`. |
| `@owns` | Source | Checked ownership transfer to the caller through a `Box<T>` result. |
| `@preserves` | Source | Storage preservation for supported Array parameters, including in-place Box payload updates. |
| `@raii` | Source | Explicit verification of the generated `Box<T>` owner type, requested from a named function or block. |
| `@realloc` | Source | A private byte-buffer resize in a verified C++ adapter. The checker independently verifies success and failure ownership without the native vouch. |
| `@refcheck` | Source | Required file-wide reference analysis from source, project or CLI. |
| `@releases` | Source | A native helper that receives a held POSIX mutex through a record parameter and releases it on return. |
| `@requires_lock` | Source | A private native helper whose caller must hold the mutex of the record passed to it. |
| `@returns_into` | Source | Verified `import cpp` with one read-only fixed integer buffer and a nullable `const T*` projected into a checked value copy. |
| `@spatial` | Source | Named functions, lexical blocks and explicit project or CLI requests. Bounds checking is already mandatory. |
| `@threadsafe` | Source | Required file-wide lock analysis for modeled operations. |
| `@typecheck` | Source | Required file-wide tagged-union analysis using native discriminator contracts. |
| `@unique` | Source | Verified `import cpp` with one read-only fixed scalar buffer. Kenbi checks pointer escape and aliasing in modeled native calls. |
| `@unsafe` | Source | A [review marker on a direct native release](cpp-verified-imports.md#reviewing-a-native-release). Kenbi checks the adapter and the generated C++ with the marker disabled and confirms that the restored marker suppresses nothing. |
| `@variant` | Source | A checked scalar `Array<T>.read(index)` result with a compiler-generated tagged union and checked projection. |
| `@verify` | Pending | A configured safety profile on a function or block. Kenbi currently reports `UNSUPPORTED_EFFECT_MODEL` for C++ in this mode. |

See the [source guide](source-kenbi-annotations.md) for supported forms and the
[native lock verification](verification/kenbi-native-locks.md) for guarded access and lock order.
See the [lock hand-off verification](verification/kenbi-lock-handoff.md)
for contracts across native helper calls.
See the [contained-jump verification](verification/kenbi-contained-jump.md)
for native recovery with a declared landing.
See the [native resize verification](verification/kenbi-native-realloc.md)
for successful and failed reallocation.
See the [distinct-object verification](verification/kenbi-native-distinct.md)
for tests of proven aliasing and missing evidence of distinctness.
The inventory verifier compares the table
with both the Kenbi registry and the selected binary.

```sh
python3 scripts/check-kenbi-annotation-inventory.py \
  --kenbi-source /path/to/kenbi-checkout \
  --kenbi /path/to/kenbi
```
