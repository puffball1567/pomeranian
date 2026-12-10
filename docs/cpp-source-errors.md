# Hosted source errors

Pomeranian supports a first typed exception profile: `throw` an `int64` error code
and handle it with `try/catch`. These are source-language errors, not JavaScript
dynamic `Error` objects or automatic translations of native C++ exceptions.

```ts
function requirePositive(value: int64): void {
  if (value <= 0) { throw 17 }
}

function checkedDouble(value: int64): int64 {
  try {
    const local = box(value)
    requirePositive(value)
    return boxRead(local) * 2
  } catch (code: int64) {
    return -code
  }
}

function result(): int64 {
  return checkedDouble(-1)
}
```

The protected scope's automatic owners are destroyed during unwinding before
the handler runs. Returning normally also performs ordinary scoped cleanup.
Neither path requires user memory release.

## Syntax and control flow

`throw expression` requires an exactly typed `int64` expression, including aliases
of that type. Zero and both integer extrema are valid error codes; there is no
sentinel code. Other integer widths require an explicit conversion. A line break
immediately after `throw` is rejected rather than inserting an empty throw.

`catch (code: int64)` and `catch (code)` have the same payload type. A catch
binding is local to its handler, may shadow outer/imported names and can be
reassigned. Ordinary local redeclaration and initialization rules still apply.
Immutable copies of the code can be used by supported scope-bound captures.

Handlers catch every source error from the protected body, including direct and
transitive calls. Nested handlers may explicitly throw another code to an outer
handler. Break, continue and return retain their usual lexical targets and
cleanup behavior; normal loop/switch checks still apply. Catching an error does
not roll back scalar assignments made before the throw. Return analysis remains
conservative: a call that may throw can also return normally, so value functions
must return on that normal path as well.

Unbound catches, catch destructuring, bare rethrow, multiple catch clauses,
`finally`, general error classes/payloads and panic/recover semantics remain
unsupported. Nonthrowing scalar [scope-exit deferred calls](cpp-deferred-calls.md)
run on both normal exits and handled source-error unwinding.

## Checked propagation and native boundaries

The frontend infers which functions can let a source error escape. KIR
independently recomputes this effect, including recursive call cycles, and
rejects inconsistent `throws` metadata. A protected body is handled by its
catch; errors escaping from that handler still propagate. All syntactic branches
are checked, not only those exercised by a test or statically likely to run.
Users do not write a throws annotation.

An escaping function must be private and return `void`. Parameters can be
copied fixed-width integers, booleans or consumed Box values with checked
`@frees` cleanup. Its body can also create and automatically clean up local
resource owners. Value-returning functions may handle errors locally and
then return their ordinary checked result. See the
[scope release contract](source-koichiro-annotations.md#releasing-consumed-box-parameters).

Generated C++ uses one private scalar error type and typed `try/catch`. Only
functions with an escaping effect, and their direct call-staging lambdas, lose
`noexcept`. Other functions and function-pointer types retain their existing
nonthrowing contract. Throwing functions cannot become callback values. Native
C/C++ imports retain their existing explicit nonthrowing requirements; this
does not enable a native exception bridge or silently catch `std::exception`,
`bad_alloc`, runtime traps or memory faults as source errors.

An unhandled source error at the executable entry or a C/C++ export is a
compile-time rejection, not an intentional crash test. A scalar export wrapper
that handles all source errors is permitted and remains nonthrowing. Source
module imports may transport private throwing helpers without turning them into
native exports. Source error operations remain forbidden in task worker graphs,
including workers that catch an error internally; general async exception policy
has not been connected.

## Ownership at exceptional joins

Scope-local Box and native C++ owners can be created, used, moved locally and
released automatically on both normal and handled error paths. Read borrows of
an outer owner remain checked by ordinary ownership/reference rules.

Rebinding or consuming an outer ownership-bearing value in either the protected
body or handler is conservatively rejected until exceptional ownership joins
are represented. This includes transfers hidden behind calls and untaken
branches. Source scalar/value updates are not transactional. Handler scope
cannot access locals declared only in the protected body, and normal reference
escape restrictions remain in force. No raw pointer escape or manual free API
is added by exception handling.

Unwinding a task handle can wait for its worker; it does not cancel the worker
or implicitly close channels. The existing communication protocol and deadlock
limitations still apply. Exceptions are not a termination, allocation-success
or arbitrary-library safety proof.

## Runtime and verification scope

Source errors opt into hosted memory/runtime metadata, including programs that
otherwise use only scalar values. Native C++ exception storage and unwinding
costs are not a bounded freestanding or real-time facility. Ordinary modules
without source errors receive no new exception helper/type from this feature.
No faster-than-Go or allocation-free exception claim is made.

Tests compare normal handling, direct/transitive/recursive propagation, explicit
rethrows, zero/extreme codes, scalar state changes and loop/switch exits with
independent handwritten Go status/error logic. Native lifetime counters check
balanced construction/destruction through both normal and exceptional paths.
Additional tests cover module/catch shadowing, separately compiled scalar C++/C
exports, rejection of unsafe boundaries and compiler memory on accepted/rejected
sources. Negative tests require ordinary compile-time failure, not signals.

Koichiro gates the compiler and generated C++ before compilation. Executed native
modes include Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.
LSan requires its independent leaking control and records runtime exclusions
separately. See [verification results](koichiro-compiler-verification.md) for actual
executed counts, durations and limitations; these do not establish full language
or arbitrary native exception support.
