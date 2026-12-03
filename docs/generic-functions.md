# Source generic functions

Checked Kinmokusei functions with type parameters can execute through both KIR
outputs. The bridge specializes each called function for its concrete argument
types and reuses that specialization. Users write one generic function:

```ts
alias Props = { value: int64 };

function MapPair<T, U>(values: [2]T, transform: (item: T) => U): [2]U {
  return [transform(values[0]), transform(values[1])];
}

const Card = (props: Props): int64 => props.value * 2;
const App = (): int64 => {
  const props: [2]Props = [{ value: 10 }, { value: 11 }];
  const results = MapPair(props, Card);
  return results[0] + results[1];
};
```

The public `examples/components/generic-props.km` prints `42` on both outputs:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/generic-props.km > program.go
go run program.go
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/generic-props.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
```

## Accepted scope

- Explicit arguments (`Identity<int64>(21)`), partial explicit arguments and
  inference from typed scalar, record, fixed-array or callback operands.
  Typed operands take precedence over untyped constants. Boolean constants can
  infer boolean; an otherwise unconstrained integer constant needs an explicit
  supported type. The bridge does not guess the machine-width `int` default.
- Higher-order functions, value-array/record results, nullable function values
  as concrete arguments, void helpers and same-type recursive calls.
- Capture-free local and anonymous arrows inside a generic function, including
  returned callbacks. Each specialization has its own lifted-function scope;
  a type parameter does not permit capturing runtime values.
- Frontend-checked `comparable` and compile-time source type-set constraints.
  Fixed-width integer arithmetic/updates, comparisons and shifts lower through
  the existing checked KIR operators after specialization. Constraint violations
  and constant overflow still fail the frontend before this adapter runs.
- Strict `===`/`!==` comparisons normalize to `==`/`!=` for the existing checked
  value profile, including constant folding. This adds no dynamic coercion or
  function-to-function equality.

For example, a numeric function can use an explicit source constraint:

```ts
constraint Integer = ~int8 | ~int16 | ~int32 | ~int64
                   | ~uint8 | ~uint16 | ~uint32 | ~uint64;

function Mix<T extends Integer>(left: T, right: T): T {
  let value: T = left + right;
  value *= 3;
  value ^= right;
  return value;
}
```

## Lowering and safety boundary

The checked AST remains immutable. Generic declaration identity and a tuple of
canonical concrete KIR types select an instance; aliases with the same value
type share it. Calls reuse instances, while newly discovered bodies are queued
for lowering. Same-type recursion reuses an already registered instance.
Display strings in frontend call-signature metadata are not reparsed as types.
The adapter reconstructs substitutions structurally within its accepted value
profile; it does not replace frontend constraint checking.

Source specializations become ordinary concrete KIR functions and therefore
ordinary Go/C++ functions, not an exported, open generic library API. Existing
constructed-KIR `any` templates still emit native Go generics/C++ templates;
that separate facility is retained. Checked relative source modules now share
concrete specializations within one linked program. Open generic library
interfaces and separately compiled generic dependencies remain pending.
Unused generic declarations are checked by the frontend but have no emitted
instance; their uninstantiated bodies are not claimed as backend-compatible.

Specialization adds no runtime type dictionaries, erased value boxes, reference
counting or manual memory management. Accepted arrays/records retain native
value copies, and callbacks retain native function-pointer representation.
Code size and build time can grow with the number of concrete instances.
Inlining, runtime speed, cold compilation time, target stack bounds and WCET
remain measurement requirements, not established consequences of specialization.

Compiler expansion guards currently reject more than **256 distinct generic
instances per module**, a concrete type argument encoded in more than **16,384
bytes**, or type-changing recursion encountered in an instance-discovery chain.
These are compiler resource limits, not embedded memory/work
budgets or a termination proof for generated recursion. No partial module is
returned when a guard fails.

Generic transparent value aliases now compose these functions; see
[generic aliases and integer min/max](generic-aliases-minmax.md).

Still unconnected: nominal generic types and methods,
first-class unspecialized generic functions, variadics, external generic library APIs,
constraint-dependent inference not recoverable from supported operands,
owner-bearing/captured environments and unsupported value families such as
strings, slices, maps and floating-point values. Use explicit supported type
arguments where the current inference boundary applies; this does not make
an unsupported value family available. The inspected frontend also requires a
typed shifted operand in the tested generic runtime-shift argument; the failure
fixture uses `int64(1) << Negative()` rather than bypassing that diagnostic.

## Verification

`TestSourceBridgeGenericDifferential` compares independently handwritten Go
with checked source -> KIR -> Go/C++ over **91 values × 40 paths = 3,640 inputs
plus entry**. It includes all eight integer widths, signed minimum divided by
minus one, wide shifts, props/array copies, callback maps, generic forwarding,
same-type recursion and type-isolated local arrows.

Four panic/trap paths, fourteen rejected sources, source relocation, repeated
lowering without AST mutation, instance reuse and the exact 256/257 expansion
boundary are separate checks. The production CLI test compiles/runs the public
example on both targets. O0/O2, Valgrind, ASan, UBSan and positive-control
standalone LSan have distinct recorded results in
[verification results](verification-results.md#k3s-source-generic-functions).
This source connection expands the existing partial portable-generics goal;
it does not complete the full goal or change its denominator.
