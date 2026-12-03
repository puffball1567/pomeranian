# Copied arrays and records in channels

`Channel<T>` transports automatically copied values: boolean, signed/unsigned
8/16/32/64-bit integers, float32/float64, fixed arrays and structural records
recursively containing those types. No application release operation is needed.

```ts
type Message = { values: [2]int64, sequence: uint64 }

function collect(input: Channel<Message>): int64 {
  let total = 0
  while (true) {
    const item = channelReceive(input)
    if (!item.ok) { break }
    total += item.value.values[0] + item.value.values[1]
  }
  return total
}

function result(): int64 {
  const input = new Channel<Message>(1)
  if (!channelHas(input)) { return -1 }
  const job = startTask(collect, input)
  if (!taskHas(job)) { channelClose(input); return -1 }
  let message: Message = { values: [20, 22], sequence: 1 }
  channelSend(input, message)
  message.values[0] = 0
  channelClose(input)
  const received = taskJoin(job)
  return received.ok ? received.value : -1
}
```

A successful send enqueues a complete value snapshot. Later mutations of the
source or a previously received value do not change queued messages. A receive
copies its value out while holding the existing channel mutex. FIFO, blocking,
capacity limits and checked close behavior are unchanged; see the
[channel contract](cpp-channels.md). A failed receive returns `ok: false` and
`T{}`: all integer/boolean leaves are zero/false and floating leaves are positive
zero, recursively through records and arrays. Empty records and zero-length
fixed arrays are valid messages. Floating transport preserves raw bit patterns,
including signed zero and NaN payloads; it does not perform floating arithmetic.

Strings, complex values, owners, references, shared/weak handles, Tasks, Channels,
dynamic containers, function values and symbolic generic values cannot be
embedded. Even zero-length arrays must have an admitted element type. Existing
array/record shape limits still apply. Channels remain synchronized copied
capabilities, separate from ordinary copied data: storing a Channel itself in
an aggregate or exporting its handle through a native/public API is rejected.
Capture/generic/indirect/foreign/nested-task worker restrictions remain in force.

Channel workers and transitive helpers can construct, inspect and update the
copied data using the existing closed worker profile. Their Task results can
also contain arrays and records. Source module imports preserve concrete shapes;
separate native clients can call public value APIs backed by private channels.
No automatic C ABI representation for arrays/records or public channel API is
introduced by this feature.

The runtime retains its automatically shared state, preallocated `std::vector<T>`
ring and mutex/condition variables. The frontend and KIR share the same admitted
data model for Tasks and Channels. No per-message node allocator, resource
counter, new runtime wrapper or release operation is added. Copy cost scales
with payload size; capacity is still an element count, not a byte budget, global
heap bound or real-time guarantee. Channel state creation still allocates and
can fail. Dropping a handle does not close communication or prove termination.

Dependency collection includes array/record data hidden in unused Channel
signatures, retaining native record declarations, array headers and IEEE guards.

See [verification](verification/channel-data.md) and the runnable
[channel-data.kirsrc](../examples/channel-data.kirsrc).
