# Hosted copied-data channels

`Channel<T>` is an automatically managed, synchronized communication capability
for concrete signed/unsigned 8/16/32/64-bit integers, `boolean`, `float32`,
`float64` and fixed arrays/structural records recursively containing those leaves.
A copied handle communicates through the same FIFO; messages are independent
value copies. See [copied-data messages](cpp-channel-data.md). The source driver connects this type through checked KIR to native C++.

```ts
function collect(input: Channel<int64>): int64 {
  let sum = 0
  while (true) {
    const item = channelReceive(input)
    if (!item.ok) { break }
    sum += item.value
  }
  return sum
}

function result(): int64 {
  const input = new Channel<int64>(2)
  if (!channelHas(input)) { return -1 }
  const job = startTask(collect, input)
  if (!taskHas(job)) {
    channelClose(input)
    return -1
  }
  for (let i = 1; i <= 12; i++) {
    channelSend(input, i)
  }
  channelClose(input)
  const sum = taskJoin(job)
  return sum.ok ? sum.value : -1
}
```

## Operations

| Operation | Contract |
| --- | --- |
| `new Channel<T>(capacity)` | One `int64` capacity; currently 1..65536 elements. Invalid capacities or allocation/construction failure produce an empty handle. Zero-capacity rendezvous is not implemented. |
| `channelHas(input)` | Reports an associated state, not readiness, queue length or whether it remains open. |
| `channelSend(input, value)` | Copies one exactly typed data value; waits while full, then returns `true` if enqueued. Empty/closed handles return `false`; close wakes waiting senders. |
| `channelReceive(input)` | Waits for a value or closure and returns `{ok: boolean; value: T}`. Buffered values remain readable after close. A closed/drained or empty handle returns `ok: false` and a recursively value-initialized payload. |
| `channelClose(input)` | Closes communication and wakes waiting readers/writers. Returns `true` only for the first successful close; repeated close or an empty handle returns `false`. |

Queue mutation and close are protected by one state-local mutex; condition
variables use predicates to tolerate spurious wakeups. FIFO is the order in
which sends successfully enqueue under that mutex. There is no deterministic
ordering or fairness guarantee among concurrent producers/consumers. All
participants observe the same close. Native mutex/wait system errors produce
checked failure, not a source exception; recovery of an entire communication
protocol after an OS synchronization error is not guaranteed.

`const` prevents rebinding a source handle but permits communication: the state
is an explicitly synchronized capability, not a deeply immutable record.
Passing/returning a channel copies its automatic shared lifetime; rebinding a
parameter does not rebind the caller. A contextual `null` is an empty handle.
Use `channelHas`, not handle equality or equality with `null`.

## Ownership and task composition

Channel arguments can be copied into `startTask`; the root worker still returns
copied data. The generated adapter first makes a private handle copy and transfers
that copy to async storage with a move contract. It does not consume the source
caller's handle. Worker functions and helpers may use channels and checked
copied-data receive snapshots in addition to the copied-data task profile. Transitive
foreign calls, unsynchronized/shared owner state, capturing/indirect workers,
generic workers and nested task creation remain rejected in KIR.

State is released automatically after the final handle disappears. `close` is a
communication operation, **not** manual memory release, and it does not destroy
other handles or discard buffered messages. Dropping a handle does not implicitly
close the channel. A blocked worker pins its channel state; the final task handle
still waits for the worker. A missing producer/consumer or missing close can
therefore deadlock. Automatic ownership is not a termination or deadlock proof.
Check channel/task creation before entering a blocking protocol; in particular,
do not send into a bounded buffer after failing to start its consumer.

Function imports between source modules can transport channels, and private
implementations can use them behind scalar C++ and C export wrappers. Channel
storage in records/arrays/collections, source captures, direct generic channel
specializations, native/public channel APIs and imported source type aliases
remain unsupported. Capture-free private function values retain their ordinary
copy semantics; this does not enable public channel-bearing callbacks.

## Runtime and target limits

The implementation uses shared state, a preallocated data ring buffer,
`std::mutex` and two `std::condition_variable` instances. Sending/receiving copied-data
messages does not allocate queue nodes. Ordinary channel parameters copy the
handle, including its reference count, rather than acquiring exclusive source
borrows. This is opt-in hosted synchronization, not a global replacement for
the compiler's automatic memory policy. Compile and link POSIX programs with
`-pthread`.

The current capacity limit is per channel, not a total heap budget or a
build-configured real-time bound. Blocking, mutex contention, native task/thread
startup and reference counting have costs; no faster-than-Go, lock-free, bounded
latency or freestanding claim is made. Unbuffered channels, `select`, timed/try
operations, cancellation, direction-only capabilities, arbitrary/reference/owner
payloads, pools and cross-target runtime contracts remain future work.

Successful buffered FIFO transfer/draining is compared with independently
handwritten Go channels and goroutines. Empty-handle operations, duplicate close
and sending after close deliberately use checked failure here, unlike Go's
nil-channel blocking and close/send panics. This is not full Go channel semantic
compatibility.

## Verification

Tests exercise copied aliases, repeated joins, close/drain behavior, all nine
scalar payloads and integer extrema, capacity bounds, partial-construction
allocation failure, multiple producers/consumers, source modules, private native
exports and left-to-right argument effects. Compiler-memory tests separately
check accepted/rejected frontend inputs and ordinary error exits. Rejected
worker graphs are checked through the source driver/KIR validator, not treated
as native crash tests.

Koichiro runs before native compilation. Native modes include Clang O0/O2 with
UBSan, GCC/UBSan, ASan/UBSan, full Valgrind and ThreadSanitizer after its race
positive control. LSan depends on its independent leaking control; unavailable
runtime modes are explicit skips, not safety evidence. Exact runs and exclusions
are recorded in [verification results](koichiro-compiler-verification.md).
