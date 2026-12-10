# Scope-exit deferred calls

Pomeranian supports `defer cleanup(arguments)` as a lexical scope-exit operation.
It complements automatic ownership; it is not a manual-memory-management API.

```ts
import cpp { record } from "applicationLog"

function finish(code: int64): void {
  record(code)
}

function run(code: int64): int64 {
  let snapshot = code
  defer finish(snapshot)
  snapshot += 1
  {
    defer finish(20)
    defer finish(30)
  } // finish(30), then finish(20)
  return snapshot
} // evaluate the result, then finish(original code)
```

The external operation in this illustration needs the ordinary native binding
catalog and its nonthrowing safety contract. A trusted catalog entry is not
automatically a Koichiro-verified external contract.

## Evaluation and lifetime

Explicit call arguments are evaluated completely, left to right, exactly once
when the declaration is reached. Independent value snapshots are retained in an inline guard.
Later assignments do not change the stored values. The deferred function is
not called until the enclosing lexical scope exits. Several guards in the
same scope run in reverse registration order. A declaration in a branch that
is not taken does not register a call.

Omitted defaults keep ordinary function-entry semantics: they are evaluated
when the deferred callee is entered, not at registration. Supply an explicit
argument when its value must be computed and snapshotted at registration.
Logical arguments retain ordinary short-circuit evaluation.

Normal fallthrough, `return`, `break` and `continue`, including supported labeled
loop jumps, destroy the guards in scopes being left. A loop body's guards run
at the end of each iteration, including before the next three-clause `for`
update; they do not accumulate until the
function returns. Explicit braced case bodies may declare guards. Direct
case-level declarations without such braces are rejected, like case locals.

A return expression is evaluated before deferred calls. Typed
[source-error unwinding](cpp-source-errors.md) also destroys the guards before
entering the matching handler. Only reached registrations run. A guard declared
inside a handler runs when that handler exits. Automatic owners and guards
follow reverse construction order as ordinary C++ locals do.

```ts
function example(value: int64): int64 {
  const owner = box(value)
  defer finish(boxRead(owner)) // read and copy now; no owner/reference retained
  const transferred = owner   // this later transfer does not invalidate the copy
  return boxRead(transferred)
}
```

Reading an already transferred owner while registering a deferred argument is
still an error. Deferred calls cannot store a borrowed reference or delay an
ownership transfer. Existing exceptional ownership-join restrictions remain
in force around `try/catch`.

Ordinary expression-sequencing restrictions also remain: when an owner read
and a stateful call cannot be used as sibling expressions, first bind the read
to an ordinary scalar local. Deferred cleanup does not relax ownership rules
elsewhere in the function.

**This is scope-exit defer, not Go's function-exit defer.** Equivalent Go tests
use small explicit functions to model the lexical boundaries. Runtime traps,
process termination and other fail-stop paths do not unwind; `defer` is not a
recovery mechanism for them.

## Checked value profile

- A statically known direct function call returning `void`.
- A direct callee taking copied fixed-width integers, booleans, float32/float64, complex64/complex128,
  strings, supported fixed/dynamic arrays, Maps, capture-free function values,
  or copyable records/value classes.
- Aggregate leaves must also be independent supported values. Owners, borrowed
  references and shared/task/channel capabilities cannot be hidden in copied
  containers or callable signatures. Existing container restrictions still apply.
- No escaping source errors. A nongeneric callee may handle its own errors locally.
- Ordinary source functions, imported source functions and catalog-described
  nonthrowing native scalar functions use the same KIR operation.
- The executable entry or an exported scalar C++/C function may use guards
  internally without changing its public ABI.

For example, `finish` from the first example can also process a retained array:

```ts
function finishWords(words: Array<string>): void {
  for (const word of words) {
    finish(len(word))
  }
}

function collect(): int64 {
  let words: Array<string> = ["first", "second"]
  defer finishWords(words)
  words = arrayWrite(words, 0, "changed").value
  return len(words)
} // finishWords receives ["first", "second"], not the changed array
```

Indirect cleanup calls, generic captures without a universal copy proof, consuming/mutable-borrow cleanup
parameters, block-form deferred code,
resource/reference/capability or escaping bound-callable captures, throwing cleanup, cancellation
and `finally` remain unsupported. Unsupported programs are rejected before
native execution. Frontend inference and independent KIR effect validation
prevent a throwing callee from being hidden behind false nonthrowing metadata.

## Generic cleanup functions

Nonthrowing generic void functions can be deferred with concrete supported
snapshot types. Ordinary inference and explicit type arguments work, including
functions with trailing defaults, rest arrays or several type parameters:

```ts
function finishBatch<T>(words: Array<T> = []): void {
  finish(len(words))
}

function runBatch(): int64 {
  let words: Array<string> = ["first", "second"]
  defer finishBatch(words)     // inferred string, original array retained
  defer finishBatch<string>() // empty default created at invocation
  words = append(words, "later")
  return len(words)
}
```

KIR validates type-argument arity, constraints and the existing resource
specialization rules before substituting the callee's capture signature. The
result must consist only of the supported independent values. A generic
parameter inferred as an internal read borrow refers to the guard's own copied
snapshot during invocation; it does not extend a borrow of the source binding.
Defaults still execute on callee entry, while explicit rest/spread operands are
packed and retained at registration. No runtime type dictionary or new KIR
operation is needed.

Generic bodies remain universally checked: a `T`-dependent capture inside
another generic function needs a recursive copy bound. Without that proof it
rejects, even when current callers choose safe concrete types. Supported
[recursive Map and callable snapshots](cpp-automatic-value-flow.md) use the
same rule. Generic source publication and concrete
[generic function values](cpp-generic-function-values.md) are separate features.
This does not add throwing generic functions or arbitrary resource/reference
specializations. Concrete calls and private generic helpers
behind ordinary imported/public wrappers are the tested profile.
Generic source-error bodies remain unavailable, including internally handled
`throw`/`try`/`catch`; a nonthrowing signature alone does not enable that body form.

Private value-class arguments retain the existing record-backed KIR layout.
Class lowering also converts expression type arguments, including nested fixed
arrays and records, after source type checking. It does not relax nominal
compatibility: distinct source classes with the same field layout are still
rejected when a single inferred type parameter would have to represent both.

## Representation and cost

KIR represents registration as `{"op":"defer","value":<direct void call>}`.
Ordinary expression/type/ownership validation applies to its arguments at the
registration site. Non-C++ emitters reject this operation instead of silently
substituting another language's defer semantics.

C++ lowering uses a noncopyable, nonmovable guard with an inline callable and
value captures. Staged values move into the capture list, avoiding an additional
string/vector copy solely to create the closure. Guaranteed C++20 copy elision constructs it directly in its
lexical destination. The destructor is `noexcept`; a compile-time assertion
also requires the callable expression to be `noexcept`. No separate heap allocation
for guard storage, dynamic registration list, reference counter or `std::function` is added.
String/vector snapshots can allocate when copied; by-value callee arguments
retain normal value semantics and may copy again at invocation. This does not
introduce recoverable allocation failure or change hosted allocation policy.
Generated capture locals are ordinary mutable snapshots so constant
arguments do not trigger Clang's unused-constant-capture warning; the stored
lambda remains nonmutable.

This does not make the deferred function allocation-free or time-bounded.
Its body can still use ordinary hosted facilities, and recursion or loops
can consume unbounded resources. The separately audited `--freestanding`
profile does not yet admit `defer`; allocation-free guard storage alone is
not a whole-program bare-metal or worst-case execution-time guarantee.

## Verification

The feature tests cover registration side effects, copied narrow/unsigned/bool
values and integer extrema, floats, strings and value aggregates, multiple arguments, reverse execution order,
nested scopes, loop exits, return operands, typed-error unwinding, owner reads
followed by transfer, module imports, and independently linked C++/C exports.
Return values, trace hashes and event counts are compared to handwritten Go
logic, including labeled loop exits, short-circuit arguments, omitted defaults
and cleanup that handles its own source error while another error unwinds.
Compiler acceptance/rejection paths and generated native programs are checked
with Koichiro before compilation
and with the applicable sanitizer/Valgrind modes afterward. Executed results,
including runtime-dependent exclusions, are recorded in
[compiler verification](koichiro-compiler-verification.md).

The value-snapshot matrix compares every retained scalar, fixed-array element,
record field and dynamic-array element across twelve scalar/string families and
96 inputs against handwritten Go. Float observations use raw bits; strings
include NUL, UTF-8 and heap-sized payloads and are compared byte by byte.
Additional cases cover mutation after registration, temporary aggregate arguments,
copied value classes, loop scopes, handled unwinding, defaults evaluated at exit,
source-module aliases and private snapshots behind separately compiled scalar
C++/C exports. The aggregate support is a value-copy feature, not a new borrow
or resource-transfer mechanism.
