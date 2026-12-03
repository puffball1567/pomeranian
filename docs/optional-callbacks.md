# Optional callbacks

The checked Kinmokusei bridge accepts concrete capture-free function types with
`| null` through KIR to both Go and C++. Optional callbacks can be passed,
returned, stored in props or fixed arrays, replaced and cleared.

```ts
alias Transform = (value: int64) => int64;
alias Props = { value: int64, transform: Transform | null };

const Card = (props: Props): int64 => {
  const transform = props.transform;
  if (transform === null) {
    return props.value;
  }
  return transform(props.value);
};
```

The complete `examples/components/optional-callback.km` checks independent
props copies, installs a transform, then clears the original slot. Both outputs
print `42`:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/optional-callback.km > program.go
go run program.go
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/optional-callback.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
```

## Contract and representation

The checked frontend retains responsibility for nullability and flow narrowing.
The bridge lowers a checked nullable function to the same concrete KIR function
signature. `function-nil` carries that exact signature; `function-isnil`
evaluates one function operand once and produces a boolean. Source comparisons
against null support `==`, `===`, `!=` and `!==`, in either operand order.
This does not enable function-to-function comparison or general union types.

Go uses a typed nil function; C++ uses a typed null `noexcept` function pointer.
There is no optional box, allocation, reference count or manual release API.
KIR zero declarations recursively initialize callable slots to nil, including
record/array storage. Source declarations still obey the frontend's separate
initialization rules; uninitialized nonnullable callbacks are not newly allowed.

The frontend rejects an unchecked nullable call, a call within the null branch,
and a call after resetting the variable to null. Use an explicit guard as above.
The inspected frontend does not narrow a nullable call on the RHS of an `||`
null test; this bridge does not bypass that check. General scalar/record nullable
types, captures, generic/variadic callbacks and foreign callback ABIs remain
unconnected. Callable-bearing aggregate equality remains rejected, even for
zero-length arrays and all-nil values.

Raw KIR can call a nil function. Generated Go panics; C++ stops with a defensive
trap, never an invalid native pointer invocation. This is not panic/recover or
unwind compatibility. The callee is selected first; ordered calls in actuals
run before deferred arithmetic and argument checks, then invocation occurs.
Direct and indirect concrete value calls share this argument lowering. Logical
operators keep conditional RHS evaluation, and nested invocations retain their
own failure boundaries. Ownership/generic argument sequencing is not broadened.

Body-local hosted owners still release automatically on normal exit. A trapping
process is not promised normal cleanup. Allocation-free representation alone
does not prove a speedup, stack limit, embedded readiness or WCET.

## Verification scope

- Source differential: **91 values × 20 paths = 1,820 inputs plus entry**, with
  an independently handwritten Go oracle, generated Go and generated C++.
- Four source panic/trap paths, eight rejected sources, relocation identity and
  the public example compiled/run on both production executable outputs.
- Native effects: **80 seeds × 6 paths = 480 inputs plus entry**, comparing
  result, trace and call count against a separate handwritten Go program.
- Ten pre-trap traces for nil invocation, direct/nested calls, division, shifts,
  array reads and logical boundaries, checked at C++ O0/O2.
- Scalar/aggregate zero initialization for ten callable result types; malformed
  nil operations, foreign ABI/equality rejection and nonmutating serialization.
- **1,024 native calls** exercising nil guards and automatic body-local owner
  cleanup. Valgrind, ASan, UBSan and standalone positive-control LSan are
  distinct gates, with actual run results in [verification results](verification-results.md#k3r-optional-callbacks).

These additions expand existing partial goals. They do not complete closures,
general nullable pointers, imports or the retained KIR -> Go -> Nim -> C route.
