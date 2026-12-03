# Checked numeric operations in task workers

The hosted C++ Task profile permits validated scalar numeric operations and
small checked result records throughout its closed transitive worker graph.
This supports numeric pipelines without changing Task scheduling, allocation,
automatic lifetime or synchronization behavior.

```ts
function normalize(value: float64): { ok: boolean, value: int64 } {
  return tryInteger<int64>(round(value))
}

function value(result: { ok: boolean, value: int64 }): int64 {
  return result.ok ? result.value : 0
}

function work(input: float64): int64 {
  const sum = checkedAdd(value(normalize(input)), int64(1))
  return sum.overflow ? 0 : sum.value
}

function result(): int64 {
  const received = taskJoin(startTask(work, 40.5))
  return received.ok ? received.value : 0
}
```

## Numeric families

| Family | Operations |
| --- | --- |
| Floating utilities | `abs`, `floor`, `ceil`, `trunc`, `round`, preserving the float32/float64 result width |
| Checked floating conversion | `tryInteger<To>` for all eight fixed-width integer targets |
| Overflow arithmetic | `checkedAdd`, `checkedSub`, `checkedMul` |
| Checked integer operations | `tryDiv`, `tryRem`, `tryNeg`, `tryAbs` |
| Saturating unary operations | `saturatingNeg`, `saturatingAbs` |
| Integer conversion | `tryInteger<To>`, `saturatingInteger<To>` |
| Integer number theory | `midpoint`, `tryGcd`, `tryLcm` |
| Unsigned alignment | `tryBitCeil`, `tryAlignUp`, `tryAlignDown`, `isAligned` |

Ordinary scalar arithmetic, bit operations, saturation, classification and
floating neighbor operations retain their existing worker support. Ordinary
expression/type validation runs first; this worker permission does not accept
invalid operand types, unrelated KIR metadata, unsupported intrinsic operators
or missing integer/floating constraints.

## Checked data across helper calls

Nongeneric helpers may take and return these exact copied shapes:

- `{ok: boolean, value: T}` for a concrete boolean, fixed-width integer or float.
- `{overflow: boolean, value: T}` for a concrete fixed-width integer.

Locals, field observations, copies and value-only construction of these shapes
are permitted. A helper can forward or reconstruct a checked result without
boxing, reference counting or user lifetime annotations. A helper can also
return `void`. The root passed to `startTask` accepts one copied-data or Channel
argument and returns copied data. [Copied task data](cpp-task-data.md) adds
fixed arrays and structural records recursively containing plain scalar data.

The flags are deliberately different. `tryInteger`, checked division and other
`ok` results return false and a zero payload on failure. Overflow arithmetic
returns `overflow: true` together with the wrapped result. It does not silently
replace that wrapped result with zero. Saturating operations clamp according to
their existing typed contracts. Midpoint/GCD/LCM and alignment retain their
documented representability and alignment rules.

Floating conversion rejects nonfinite or out-of-range values before a native
integer cast. The verification includes `-fsanitize=float-cast-overflow`.
Division by zero, signed-minimum division, magnitude overflow, invalid alignment
and unrepresentable results use checked data; negative tests do not execute
deliberately crashing arithmetic. Floating math retains its existing treatment
of signed zero and infinities. NaN payload/sign preservation is not promised
across math operations; exact storage transport is a separate contract.

## Worker boundary and cost

Owned/borrowed/reference-bearing data, strings and dynamic containers remain
rejected. Fixed arrays and structural records of plain data are permitted. Foreign/native calls remain rejected
even with a trusted scalar contract, as do generic/indirect workers, nested task
starts, source exceptions and explicit trap statements. The graph check covers
transitive helpers and untaken branches. Scalar mathematical support alone is
not permission to share mutable native state.

These operations reuse the existing native scalar/checked-value lowering.
Small result records are ordinary C++ values. No new allocator, runtime wrapper,
refcount or application release API is introduced. Hosted tasks still pay
their existing native async/shared-state costs; this does not establish a
bounded runtime, lightweight scheduler or real-time profile.

See [verification results](verification/numeric-workers.md) for the independent
Go corpus, complete response comparisons, allocation observations and exact
tool scope. The runnable source is
[numeric-workers.kirsrc](../examples/numeric-workers.kirsrc).
