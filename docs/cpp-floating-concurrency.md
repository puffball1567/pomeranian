# Floating tasks and channels

The hosted C++ source profile accepts `float32` and `float64` arguments/results
for Task workers and payloads for synchronized Channel values. They use the
existing automatic lifetime and checked operation rules; no application
release operation is added.

```ts
function echo(input: Channel<float64>): float64 {
  const received = channelReceive(input)
  return received.value
}

function result(): int64 {
  const input = new Channel<float64>(1)
  const job = startTask(echo, input)
  if (!channelHas(input) || !taskHas(job)) {
    channelClose(input)
    return 0
  }
  channelSend(input, 3.5)
  channelClose(input)
  const received = taskJoin(job)
  return received.ok && received.value == 3.5 ? 42 : 0
}
```

Workers may have different scalar argument/result types: a worker can decode
integer IEEE bits into a float or return the bits of a floating argument.
`float32` and `float64` are distinct; sending or starting with a different
width requires an explicit conversion. Floating storage follows the existing
[bit-pattern profile](cpp-floating-bits.md) in the default nontrapping floating
environment. Transport does not perform arithmetic or normalize NaNs. Ordinary
arithmetic and native math retain their documented floating-point rules.

The closed transitive worker graph permits scalar arithmetic/conversions,
integer/float scalar bit casts, `isFinite`, `isNaN`, `isInfinite`, `signBit`,
`copySign`, `nextAfter`, `nextUp` and `nextDown`.
[Numeric workers](cpp-numeric-workers.md) additionally support typed
`abs`/`floor`/`ceil`/`trunc`/`round`, checked numeric conversion and scalar result
records across helper calls. Array bit casts,
owners, general collections, captures/indirect calls, generics, foreign/native
functions and nested task starts remain outside this worker profile. A helper
in an untaken branch is still checked. This restriction concerns concurrent
workers; it does not remove those features from ordinary source functions.

Scalar task arguments are snapshots. Task copies and repeated joins observe
the same stored result. Rebinding a by-value Task parameter creates a private
handle replacement; it does not rebind the caller's variable. The final async
state automatically waits for completion, including when no explicit join was
requested. This cleanup may block and is not a real-time guarantee.

Channel copies share one protected FIFO. Capacity is an explicit element count,
currently 1..65536. Queues allocate storage at creation; existing queue aliases,
sends and receives do not add per-message allocation. `channelClose` signals
end-of-stream and releases blocked operations; it is not manual memory release.
Dropping a handle does not close a channel or make an unfinished protocol
terminate. Queued values remain readable after close. Drained/empty reads return
`{ok: false, value: +0}`; duplicate close and closed/empty sends return false.

IEEE platform checks and fast/finite-only math rejection apply to otherwise
unused floating Task/Channel signatures and null handles. These facilities
require the hosted heap/thread runtime. On POSIX, compile/link with `-pthread`.
Floating types do not change native thread-start costs, shared-state reference
counting, capacities or existing public/aggregate/capture/generic handle
restrictions. Private tasks/channels can implement value-only C++ APIs or
explicit scalar C ABI entries.

The [verification report](verification/floating-concurrency.md) records Go
comparisons and the exact sanitizer/Memcheck/race-detector scope. The runnable
source is [floating-concurrency.kirsrc](../examples/floating-concurrency.kirsrc).
