# Shared compile-time scalar constants

Top-level fixed-width integer and boolean constants now reach both KIR output
targets, including named imports from relative source modules. Configuration
values, masks and limits can be shared by ordinary functions, capture-free
components and supported generic functions without mutable global storage.

```typescript
// settings.km
const Maximum: int64 = 21;
const Scale: int64 = 2;
const Enabled: boolean = true;
```

```typescript
// main.km
import { Maximum, Scale, Enabled } from "./settings";
const Card = (value: int64): int64 => {
    if (Enabled) {
        return min(max(value, int64(0)), Maximum) * Scale;
    }
    return 0;
};
const App = (): int64 => Card(50);
```

The runnable example is `examples/components/constants/main.km`:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/constants/main.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/constants/main.km > program.go
go run program.go
```

Both outputs print `42`. The examples use existing named imports; no new
`export` syntax or external package ABI is required.

## Semantics and implementation

The frontend checks declarations, scopes and types. The adapter collects
top-level value declarations separately from const arrows, resolves all
accepted constant dependencies before lowering function bodies, and caches
values by checked declaration identity. Same-spelled constants in separate
modules and locals shadowing a global remain distinct. The cache never depends
on a local function or generic specialization environment, and lowering does
not mutate checked AST nodes.

All eight fixed-width integer types and boolean work. Explicitly typed values,
transparent scalar aliases and inferred supported types such as
`const Count = uint16(1234)` preserve their width. Untyped constant expressions
fold exactly before the declared result is bounded; typed intermediate
overflow is rejected even if a later expression would return inside the range.
Constant `min`/`max`, masks, comparisons and references to other checked scalar
constants compose with the existing constant evaluator.

Accepted constants become existing typed KIR literals at their use sites.
This adds no global initialization routine, module instance, heap allocation,
reference count or user-managed lifetime. It does not establish universal
allocation freedom or benchmark performance for whole generated programs.

Dependency resolution rejects cycles or more than 128 simultaneously active
resolutions. This is a compiler recursion guard, not a bound on total source
constants, generated stack use or runtime WCET. Frontend declaration-order
rules still apply: resolving checked metadata does not make unchecked forward
references or cycles legal.

## Boundaries

Mutable globals, runtime-initialized global `const` values, global arrays or
records, function-valued storage other than existing const arrows, strings,
floats and machine-width defaults remain unconnected. A runtime initializer is
rejected even if the global is unused or a short-circuit expression makes its
result predictable; initialization must not silently disappear. Local runtime
`const` initializers keep their existing once-only value-slot semantics.
This is not an implementation of cross-module global initialization order or
an externally consumable constant library API.

## Evidence

The independent handwritten-Go oracle covers **91 values × 24 paths = 2,184
inputs plus entry** across four files. It tests width boundaries, masks, exact
folding, shadowing, callbacks, generic inference, records/arrays, switches and
loops. Four additional dynamic failures compare Go panic and C++ O0/O2 traps.
Fourteen invalid sources, cycle/depth metadata guards, repeated immutable
lowering, relocation and the production CLI are separate checks. Actual
memory-tool and regression results appear in
[verification results](verification-results.md#k3v-shared-compile-time-constants).
