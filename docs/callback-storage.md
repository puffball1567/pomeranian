# Callback fields and fixed arrays

Capture-free function values can be stored in structural record fields and
fixed arrays, including nested combinations. The direct Kinmokusei bridge
connects construction, assignment, copying, range iteration, returned values
and indirect calls to both Go and C++. Existing checked field/index paths are
reused; this is not a component-specific runtime or source-text rewrite.

```ts
alias Transform = (value: int64) => int64;
alias Props = { value: int64, transform: Transform };

const Double = (value: int64): int64 => value * 2;
const Increment = (value: int64): int64 => value + 1;
const Card = (props: Props): int64 => props.transform(props.value);

const App = (): int64 => {
  let props: Props = { value: 21, transform: Double };
  const original = props;
  props.transform = Increment;
  const components: [2](props: Props) => int64 = [Card, Card];
  if (Card(props) == 22) { return components[0](original); }
  return 0;
};
```

This complete example is `examples/components/callback-props.km`. Both outputs
print `42`; replacing `props.transform` does not alter the copied `original`.
From the project root:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-frontend> \
  -backend go -entry App -executable examples/components/callback-props.km > program.go
go run program.go
go run ./tools/kinmokusei-bridge -frontend-root <path-to-frontend> \
  -backend cpp -entry App -executable examples/components/callback-props.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
```

This remains a development bridge, not the frontend's normal build/run path,
JSX rendering, event scheduling or reactive state.

## Storage, evaluation and lifetime

Function fields/elements use the existing exact concrete
[function-value signature](function-values.md). Constructors require every
field/element with matching types. Normal record, array and mixed-path writes
can replace a callback; numeric compound operations cannot operate on callbacks.

Go uses native function fields and arrays. C++ uses native structs and
`std::array` containing nonthrowing function pointers. No capture box, managed
reference count, manual release operation or new allocation manager is added.
Copying an aggregate copies its callback selection and value data; it does
not share a mutable callback slot. Range iteration snapshots the source array,
so changing its elements in the loop does not replace the snapshot's callbacks.

An indirect call obtains the selected function value before evaluating its
actuals. Returning a temporary props record or callback array does not leave a
reference to that container: the callable pointer is copied out before the
temporary expires. Index and RHS computations remain once-only, including
callback-producing calls with observable effects. Failed index selection must
not execute call actuals; a failed assignment destination still evaluates the
RHS as required by Go's assignment order. Separate trace tests check both.

Callbacks may automatically manage hosted body-local owners under the existing
KIR memory policy. No owned reference may be hidden in a stored capture
environment: captures and owner-bearing signatures remain unsupported.

## Validation boundaries

- KIR declarations containing callbacks support recursive nil initialization.
  Source initialization and null guards remain checked by the frontend; see
  [optional callbacks](optional-callbacks.md). This does not permit unchecked
  calls through a source nullable value.
- Function-bearing arrays/records cannot use equality or ordering, even when
  C++ could compare the underlying pointers. The check is recursive, including
  zero-length arrays. C++ emits no default equality operator for such records.
  Ordinary comparable KIR records retain their equality implementation.
- Captured environments, method values and
  generic/variadic callable signatures remain unconnected. This is a concrete
  storage contract, not a whole-program non-null/escape proof.
- Record layouts and callbacks cannot cross the current foreign/C ABI
  boundary, including callbacks nested inside arrays. Source imports and the
  older checked-Go adapter's callback lowering are separate work.
- Heap-free callback representation is not a stack bound, timing guarantee or
  benchmark. Large aggregate copies and indirect-call overhead remain subject
  to the project's performance requirements.

## Verification

`TestSourceBridgeCallbackStorageDifferential` compares independently handwritten
Go with source -> checked AST -> KIR -> Go/C++ over **91 values × 24 paths =
2,184 inputs plus entry**. It covers props, nested storage, field/element
replacement, snapshots, returned temporaries, range iteration, higher-order
fields, component arrays, void/bool callbacks and unsigned arithmetic. Four
runtime panic/trap cases, eight rejected sources and relocation checks are
separate. The production CLI test compiles/runs the public example on both
targets.

`TestCallbackStorageForeignDifferential` compares **80 seeds × 8 paths = 640
inputs plus entry**, including result, state trace and call count, against
handwritten Go. `TestCallbackStorageFailureOrder` compares five pre-trap traces
for stored-callee selection and assignment failure. The hosted-body safety
test invokes a stored callback with automatic owner release **1,024 times**.
Schema/equality/initialization/ABI checks and unchanged serialized KIR have
dedicated tests.

Executed tool results and regression scope are recorded in
[verification results](verification-results.md#k3q-callback-fields-and-fixed-arrays).
These additions expand existing partial goals without changing checklist rates.
