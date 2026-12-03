# Field initialization through constructor recovery

A constructor can initialize required fields on both the normal and recovered
paths of a source `try/catch`:

```ts
class Reading {
  value: int64;

  constructor(input: int64) {
    try {
      if (input < 0) { throw input; }
      this.value = input + 1;
    } catch (code) {
      this.value = 42;
    }
  }
}

function result(): int64 {
  return new Reading(-7).value;
}
```

The [public example](../examples/constructor-try-fields/main.kirsrc) returns
`42`. It also exercises a heap-backed binary string initialized before the
error, a fresh handler value and independent class/string copies after recovery.
A normal continuing protected path and its handler initialize the same
fresh field set. A protected arm that only throws contributes no successful
field values, so its handler can provide the complete initialization alone.

The successful arm of an `if/else` can also initialize fields when the opposite
arm always throws. Both guard polarities are accepted:

```ts
class CheckedReading {
  value: int64;

  constructor(input: int64) {
    try {
      if (input >= 0) {
        const scoped = box(input + 1);
        this.value = boxRead(scoped);
      } else {
        throw input;
      }
      this.value += 1;
    } catch (code) {
      this.value = 42;
    }
  }
}
```

The continuing path can read and update those initialized fields. Branch-local
bindings, owners and deferred cleanup keep their original lexical scopes; they
do not become visible in the following statements. A path that continues
without initializing the required fields is still rejected. See
[guarded-initialization verification](verification/constructor-try-guards.md).

An error-only guard can also initialize fresh fields before throwing:

```ts
class ReadingAttempt {
  attempts: int64 = 0;
  value: int64;

  constructor(input: int64) {
    try {
      if (input < 0) {
        const scoped = box(input);
        this.value = boxRead(scoped);
        this.attempts += 1;
        throw input;
      } else {
        this.value = input;
      }
    } catch (code) {
      this.value = 42;
    }
  }
}
```

The fresh `value` assigned in the failing branch is abandoned. The handler must
initialize its own `value`; it cannot read the partial protected value. In
contrast, `attempts` was initialized before entering try, so its increment
survives recovery. Heap-backed strings and Box locals unwind automatically;
branch-local deferred work runs before the handler. The
[public example](../examples/constructor-abandoned/main.kirsrc) also checks
long-string copies and both successful/recovered construction. See
[abandoned-initialization verification](verification/constructor-abandoned.md).

## Field state and scopes

Incoming fields that were already initialized remain live across recovery.
Writes made before an error remain visible to the handler and subsequent
constructor work. They are not rolled back when the protected scope unwinds.

Fresh protected declarations stay inside that scope. The handler starts with
the field set established before entering try; it cannot read a newly assigned
protected field merely because some throwing path assigned that field first.
It must initialize its own fresh fields before reading them. Protected-only
fresh values are not promoted into later constructor scope when every protected
path throws. Constructor code after the join sees the successfully returned
field group.

Arguments, catch names and local declarations keep their lexical scopes and
ordinary type/TDZ checks. Mutable catch codes, initialized aggregates, owning
strings, scope-local Box transfers and deferred snapshots compose. A whole-object
snapshot requires all class fields to be initialized on that path. Class copies
and bound methods retain independent value semantics.

## Lowering and costs

`class_try_initialization.cpp` recognizes complete field groups, validates local
control transfers and applies a **4,096-statement budget** to each initialization
try, including both arms and nested statements. It does not clone case suffixes.
Arm analysis uses the same error-guard/continuation separation as materialization,
so an always-throwing alternative does not count as an incomplete successful
initializer. Separation moves the continuing branch into a lexical block rather
than duplicating its statements.
`class_initialization_leaves.cpp` carries protected-error and scoped-local
information while analyzing the arms. `class_constructors.cpp` lowers them to
one private immediate helper: each successful arm returns the same field group
from its own scope. A throwing-only arm has no synthetic unreachable return.

Incoming written fields are explicit mutable value parameters. Their values
survive protected-scope unwinding. Fresh fields and catch-local values remain
arm-local until a successful return. Deferred cleanup occurs after the returned
values are evaluated and before the completed group reaches the caller.
Existing source effect inference and KIR type/ownership checks validate the
result; no new public KIR operation, error representation or runtime is added.

Scalar field groups use ordinary values; owning fields retain their existing
copy/move costs. This does not add reference counting or per-object tracing.
Exception allocation and ordinary string/owner costs retain the hosted profile.

## Limits and boundaries

Mismatched normal/handler fresh field sets, incomplete successful paths,
partial-object reads and loop-first initialization remain rejected. Constructor
completion returns, traps and transfers leaving the helper are outside this
initialization-join profile. Existing completed-constructor return forms remain
a separate profile. Labels must resolve within the generated helper.

The handler must recover without letting a source error escape. Nested field
initialization helpers remain subject to the existing rule against escaping
errors from value-returning functions. This does not add general exceptional
outer-owner consumption/rebinding joins, throwing callbacks, arbitrary error
types, finally, native exception translation or source manual regions.

An error-only guard arm needs syntactically non-fallthrough control, such as an
explicit `throw`. A call to a throwing `void` helper alone can still return
normally and therefore does not prove that its branch cannot continue. This
profile does not infer a `never` result from a helper's implementation.

Imported source helpers may raise codes that construction handles locally.
Concrete scalar C++ and selected C ABI wrappers stay nonthrowing; literal public
source-class ABI is unchanged. Freestanding and real-time exception bounds remain
separate work. Native/allocator exceptions are not source-error codes.

See [executed verification](verification/constructor-try-fields.md).
