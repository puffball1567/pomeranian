# Runtime assertions and fail-stop control

```ts
function checkedIndex(index: int64): int64 {
  assert(index >= 0);
  if (index < 16) {
    return index;
  } else {
    trap();
  }
}
```

`assert(condition)` evaluates one boolean operand once. A true condition returns
boolean true; a false condition calls the generated trap primitive. Checks remain
enabled independently of the C++ `NDEBUG` macro. Ordinary functions and local
callables named assert shadow the builtin, as with other expression builtins.
Unlike `staticAssert`, the condition may depend on runtime values and call functions.

`trap();` is a reserved standalone statement with no arguments. It never returns.
Return analysis recognizes it inside branches, switches and lowered loops;
statements after an unconditional trap are rejected as unreachable. It is not an
expression, and functions consisting only of a trap need no dummy return value.
Loop return analysis remains conservative: even a do-while body that always
traps requires a trailing return in a value-returning function.

Both operations use the existing C++ trap primitive. They do not throw an
exception, implement panic/recover, unwind the stack or promise destructor and
resource cleanup. They are intended for unrecoverable contract violations, not
ordinary recoverable errors. Trap instructions and debugger/OS signals are target
dependent. No diagnostic-message API or configurable recovery handler is provided.

KIR validates these operations independently of the frontend. Effect analysis
treats runtime assertions and functions containing traps conservatively when
sequencing expressions. The retained Go emitter rejects these operations instead
of silently omitting them or substituting recoverable panic semantics.

Tests cover successful assertions against a handwritten Go oracle, abnormal
termination in multiple control-flow forms, invalid operands, unreachable code
and single evaluation. The successful workload is also included in compiler
memory-safety tests. This does not establish exception handling or general
program memory safety.
