# Copied arrays and records in tasks

`Task<T>` can return concrete scalar data, fixed arrays and structural records
whose fields recursively contain only those data types. A worker can take the
same data or a synchronized Channel capability as its single argument. Argument
and result shapes may differ.

```ts
type Request = { values: [2]int64, step: int64 }
type Response = { total: int64, values: [2]int64 }

function work(request: Request): Response {
  let values = request.values
  values[0] += request.step
  return { total: values[0] + values[1], values: values }
}

function result(): int64 {
  let request: Request = { values: [20, 21], step: 1 }
  const job = startTask(work, request)
  request.values[0] = 0
  const received = taskJoin(job)
  return received.ok ? received.value.total : 0
}
```

The caller passes a complete value snapshot before async launch. Changing the
caller variable afterward cannot change the worker's argument. A result is
stored in the shared future state. Each `taskJoin` returns an independent copied
`{ok, value}` snapshot, so modifying a previous join result does not mutate the
stored future value or another join. Copying a Task handle continues to share
its operation; it does not create another worker. Rebinding a by-value Task
parameter does not rebind the caller's handle.

Supported leaves are boolean, signed/unsigned 8/16/32/64-bit integers, float32
and float64. Fixed array and structural record shape checks recurse through
all elements/fields, including zero-length arrays. Strings, complex values,
owners, references, shared/weak handles, tasks, channels, dynamic containers and
function values cannot be embedded in copied task data. Source array/record
storage limits still apply. Task handles themselves retain their existing
aggregate-storage, capture, generic, foreign and public ABI restrictions.

Channel arguments remain a separate synchronized capability. The same copied
data types can now be transported as [Channel payloads](cpp-channel-data.md).
Data snapshots cannot contain channels or any other lifetime-bearing handle.

Closed workers support ordinary copied-data locals, helper arguments/results,
array construction/indexing/length and updates, record construction/field
updates and spreads, alongside their existing scalar/numeric operations.
Ordinary type, index, initialization and metadata checks still run first.
Indirect/generic workers, foreign calls, owners, borrowed references, nested
Task starts, source exceptions and explicit traps remain rejected, including
transitive helpers and untaken branches. This is a partial hosted concurrency
profile, not unrestricted C++ shared-state threading.

A null `Task<T>` joins to `{ok: false, value: T{}}`: integers/booleans are zero/
false, floating leaves are positive zero and arrays/records initialize every
member recursively. Copying float payloads does not perform arithmetic or
canonicalize NaNs; the existing default nontrapping IEEE transport profile
applies. Floating math has its separate NaN propagation contract.

Generated C++ uses native record/std::array values and the existing shared-
future/async runtime. No leaf wrapper, allocator, per-field reference counter or
application release operation is added. Copying larger data has its ordinary
size-dependent cost; async state allocation and thread-start costs remain.
The final state drop still waits automatically for worker completion.

Record dependency collection, array headers and IEEE guards include data hidden
inside unused Task signatures. This prevents signature-only compilation or
floating-profile omissions. Private tasks can implement public value-only C++
functions and explicitly selected C ABI entries; Task handles remain private.

See [verification results](verification/task-data.md) and the runnable
[task-data.kirsrc](../examples/task-data.kirsrc).
