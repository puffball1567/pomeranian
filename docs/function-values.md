# Capture-free function values

The direct checked Kinmokusei adapter and both KIR emitters accept concrete
function values. This connects callbacks to executable programs, not just to
constructed IR. It does not implement captured environments or a UI runtime.

```ts
alias Transform = (value: int64) => int64;
const Double = (value: int64): int64 => value * 2;

function Apply(transform: Transform, value: int64): int64 {
  return transform(value);
}

const App = (): int64 => Apply(Double, 21);
```

`examples/components/callbacks.km` additionally passes a component accepting
named record props and returning view data. Use the documented bridge with
`-entry App -executable` and either `-backend go` or `-backend cpp`; both
generated programs print `42`. See [component execution](function-components.md)
for complete commands. The ordinary frontend build/run command is not connected.

## Representation and execution

`FunctionType(parameters, result)` produces a canonical `function:` signature.
`FunctionInfo` validates every concrete parameter and result recursively.
Parameters/results may be fixed-width integers, booleans, value arrays/records
or other function values; only a result may be `void`.

- `function-ref` names an ordinary nongeneric internal function by its resolved
  symbol and carries its exact function type. It does not execute the body.
- `indirect-call` stores the callee as argument zero and actuals afterward.
  The result and every actual must match that signature; untyped integer
  constants must fit the expected width.
- Function parameters, return values, local aliases and mutable local bindings
  use value semantics. KIR function locals support nil initialization; checked
  source nullable callbacks require appropriate guards. Function equality
  remains rejected. See [optional callbacks](optional-callbacks.md).
- Top-level const arrows, local const arrows and anonymous expression/block
  arrows are lifted to ordinary functions. Mutable local arrow initializers
  receive a function value slot, so later assignments change subsequent calls.
  Each lifted body has an independent value scope: captured values are rejected.

Go emits native function types and calls. C++ emits exact `noexcept` function
pointers using `std::add_pointer_t`; no `std::function`, reference-counted
callable box or capture allocation is introduced. Indirect calls snapshot the
callee, then evaluate ordered calls in actuals before deferred arithmetic,
then invoke the snapshot. Logical RHS evaluation remains conditional.
A defensive null check traps instead of invoking an invalid native pointer;
checked source supports null guards through the optional-callback contract.

Unknown indirect calls conservatively carry observable effects through the
call graph. Enclosing binary/direct-call expressions therefore preserve Go's
call order, including a callback whose ordinary body calls a trusted foreign
function. Record/array type dependencies inside higher-order signatures are
collected before native declarations. Serialization, executable symbol remapping
and source relocation preserve resolved identity without mutating input IR.

## Safety and remaining boundaries

Callable signatures cannot contain managed owners or generic parameters.
Callbacks may create and automatically release hosted owners inside their
bodies under the existing memory policy; users do not release these manually.
Capture-free pointers do not need a shared lifetime manager, but captured
environments will require a separate checked ownership/escape representation.

Still rejected or unconnected:

- Captures, shared mutable environments, method values and escaping borrows.
- Function-to-function comparison. Initialized and nullable callable
  array elements/record fields are connected; see [callback storage](callback-storage.md).
- Generic/variadic callable signatures and references to templates.
- References to foreign/C ABI functions and callback parameters crossing those
  ABIs. An internal wrapper may call a separately checked trusted foreign
  function; that does not connect `import cpp` or establish a koichiro contract.
- Source imports, package-level mutable initialization and the older checked-Go
  adapter's function-value lowering.

This increment supplies callback-based component composition, not JSX, events,
reactivity or lifecycle management. Allocation-free representation also does
not establish a speedup, stack bound or WCET; indirect calls can still cost more
than inlined direct calls. Performance remains a separate measured requirement.

## Evidence

`TestSourceBridgeFunctionValueDifferential` compares independently handwritten
Go against checked source -> KIR -> Go/C++ for **91 inputs × 24 paths = 2,184
comparisons plus entry**. Paths include callbacks, higher-order returns and
calls, mutable slots/snapshots, anonymous arrows, recursion, loops, value-copy
record/array signatures, void callbacks and all eight integer widths.
Four runtime panic/trap paths, six currently rejected sources and relocation checks
cover additional boundaries. `TestFunctionValueExecutableCLI` builds and runs
the public callback example on both targets.

`TestFunctionValueForeignDifferential` separately compares **80 seeds × 6 paths
= 480 inputs plus entry** against handwritten Go, checking result, state trace
and call count around callee selection, actuals, nested invocation and siblings.
`TestFunctionValueOwnedBodyNativeSafety` checks **1,024 native calls** with an
automatically released scalar owner inside the callback. KIR validation and
identity tests cover malformed signatures, ABI/storage restrictions, invalid
actuals and unchanged serialized input.

Actual Valgrind, ASan, UBSan and separate positive-control LSan results are
recorded in [verification results](verification-results.md#k3p-capture-free-function-values).
The fixed progress checklist marks the function-value/closure goal **partial**:
working callbacks do not complete captured closures.

Callback storage adds a separate 2,184-input source matrix, 640-input native
effect matrix, five pre-trap traces and hosted-body cleanup verification. The
two former field/array rejection cases are now covered positively by that
matrix; the K3p historical run retains its original eight-case count.
