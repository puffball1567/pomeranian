# Generic value aliases and integer extrema

The checked Kinmokusei bridge connects transparent generic aliases and integer
`min`/`max` to both Go and C++ output. This is a source-usable increment, not
complete named-type or numeric support.

```typescript
alias Props<T> = { value: T, low: T, high: T };
alias Transform<T> = (value: T) => T;

function Clamp(props: Props<int64>): int64 {
    return min(max(props.value, props.low), props.high);
}
```

`examples/components/typed-props.km` combines these types with capture-free
`Card`/`App` arrows and a callback. It prints `42` on both targets:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/typed-props.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/typed-props.km > program.go
go run program.go
```

## Alias contract

Aliases can expand to fixed-width scalars, booleans, structural records,
recursive fixed arrays and concrete capture-free function signatures. They
compose nested aliases, checked constraints, nullable callbacks, parameters,
results and generic inference. The adapter uses the frontend's checked
declaration identity and expanded type metadata, not source-text substitution
or a second rebinding of parameter names. Transparent identity conversions
evaluate their operand once and introduce no nominal wrapper.

Missing expansion metadata, wrong arity or unsupported outer shapes fail closed.
An expansion deeper than 128 alias nodes is rejected, including malformed
cyclic metadata. This compiler guard is not a runtime stack or WCET guarantee.
The generated Go does not require experimental generic alias support: aliases
resolve to the existing concrete KIR value representations.

Nominal types, recursive/reference aliases, slices, managed fields, captured
environments and foreign ABI layouts remain unconnected. In particular,
casting an unannotated array literal to a fixed-array alias is a separate
slice-to-array conversion; create a typed fixed array first. Aliases do not
make otherwise unsupported underlying types available.

## Integer min/max contract

Both operations accept one or more operands of one supported fixed-width
integer type, plus representable untyped constants. All eight signed/unsigned
8/16/32/64-bit types work. Exact constant calls fold before runtime contextual
typing; every typed operand is checked, even if it is not selected. Runtime
calls evaluate every operand once, preserve ordered nested calls and retain
division, negative-shift and bounds failures. Nonconstant min/max also counts
as a call for fixed-array len/cap and range evaluation rules.

KIR represents this as `op: "minmax"`, `operator: "min"` or `"max"`, a concrete
integer `type`, and nonempty `arguments`. Go uses its native builtins while
retaining typed constants. C++ uses fixed-width local temporaries and one
comparison per remaining operand. No initializer-list container, generic
dictionary, reference-counted box or heap-backed argument frame is introduced.
Owner-bearing argument trees are rejected; ordinary scalar helpers may manage
their own body-local owners and release them automatically on return.

Machine-width defaults, floats, strings, complex values, spread arguments and
explicit type arguments to these builtins are outside this connected profile.
Source generic functions may still specialize a fixed-width clamp helper.
Tool cleanliness and O0/O2 agreement do not establish performance superiority.

## Verification

Independent handwritten Go oracles cover 2,912 alias inputs and 3,640 min/max
inputs, each with an entry probe. Eleven additional source panic/trap paths
(including a dedicated fixed-array len/cap/range failure fixture),
480 separately linked native-effect inputs plus entry, six pre-trap traces,
metadata/rejection boundaries and a 1,024-iteration owner-cleanup workload
exercise composition rather than fixture-specific emission. Results and
Valgrind/ASan/UBSan/standalone-LSan evidence are recorded in
[verification results](verification-results.md#k3t-generic-aliases-and-integer-minmax).
