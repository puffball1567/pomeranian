# Fixed-width enums through KIR

Checked Kinmokusei enums with an explicit fixed-width integer base can now be
executed through both Go and C++ output. They compose with relative imports,
scalar constants, switches, fixed arrays, structural records, capture-free
callbacks and supported generic value functions.

```typescript
// state.km
enum State: uint16 { Empty, Ready = 41, Complete }
alias Props = { state: State, advance: (value: State) => State };
function Next(value: State): State { return min(value + 1, State.Complete); }
```

```typescript
// main.km
import { State, Props, Next } from "./state";
const Card = (props: Props): State => props.advance(props.state);
const App = (): int64 => int64(Card({ state: State.Ready, advance: Next }));
```

The production CLI example prints `42` on both targets:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/enums/main.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/enums/main.km > program.go
go run program.go
```

## Value and type contract

All eight signed/unsigned fixed-width integer bases work, including transparent
scalar aliases. Members use the frontend's checked integer values: implicit
numbering, explicit constant expressions, signed minima and unsigned maxima
retain their exact values. Duplicate member values are legal, but using both
as duplicate switch cases is rejected. Checked enum/member declaration
identities, not source spelling, resolve references across modules.

Source enums remain nominal. A runtime underlying integer or a different enum
is not implicitly assignable; explicit `State(value)` conversion is required.
The frontend checks this before any representation lowering. Untyped
representable constants retain frontend assignment rules. Conversion of a
runtime integer truncates to the declared width just as Go does; conversion of
an out-of-range constant is rejected. Unlisted representable values are valid:
`State(7)` does not require a declared member and can reach a switch default.

Typed arithmetic, shifts, bit masks, comparisons and `min`/`max` use the same
fixed-width scalar operations as existing KIR. Constant folding rejects typed
intermediate overflow. Integer range keeps an independent same-width counter
and snapshots its bound; changing the iteration binding does not change the
number of iterations. Enum values also work in copied arrays/records, nested
updates, callback signatures, nullable callback slots and generic props.

## Representation and boundaries

This is a closed-world source-to-value translation, **not nominal type metadata
in KIR or a public enum library ABI**. After source checking, enums lower to
their fixed-width integer representation. Supported generic value bodies may
share a specialization when representations match. Dynamic method sets, reflection, type
assertions, dynamic interfaces and foreign nominal contracts are not part of
this path; code requiring them is not silently approximated. In particular,
this representation must not be reused for future nominally observable
operations without extending type identity handling.

No runtime enum descriptor, wrapper allocation, reference count, destructor or
membership check is added. Users do not manage enum memory manually. These
facts describe this lowering, not a whole-program allocation-freedom,
performance or WCET guarantee.

The default `enum E { ... }` uses machine-width `int` and remains unconnected.
Fixed-width distinct underlying types and direct value-receiver methods now
connect through [scalar value methods](value-methods.md). Machine-width `uint`,
pointer receivers, bound method values and external/C ABI enum imports or
exports remain unconnected.
Source export handling is described in [source modules](module-exports.md).
This enum path does not connect KIR to the retained Go-to-Nim-to-C route.

## Verification

An independent handwritten-Go oracle uses actual Go defined integer types,
not the generated KIR representation. The four-file matrix exercises
**91 values × 32 paths = 2,912 inputs plus entry**, including all eight widths,
unlisted enum values, wraparound, narrow shifts, signed minimum division,
callbacks, imports, generic inference, aggregates and iteration. Four dynamic
failure paths compare Go panics with C++ O0/O2 traps. Nineteen rejected sources
cover nominal mixing, malformed declarations, overflow and unsupported types.
Identity/metadata tests verify immutable reuse, relocated modules, missing or
cross-enum member identities and malformed resolved values. The CLI example
runs without a handwritten entry driver.

Actual tool and regression results are recorded in
[verification results](verification-results.md#k3w-fixed-width-source-enums).
