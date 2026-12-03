# Freestanding source profile

`kir-source -freestanding` selects a checked subset for C++ output.
Source functions can use fixed-width integers, booleans, local bindings,
direct calls, arithmetic, lexical blocks, conditionals, scalar value switches
and loops. Switch cases can use runtime scalar labels, nested switches,
fallthrough and loop control. Conditional expressions can select scalar or
bounded aggregate values lazily; fixed-width integer `min`/`max` are allowed.
Unsigned fixed-width bit counts, rotations, reversal, width/power-of-two queries,
checked and saturating integer arithmetic, and runtime assertions are also
available. Checked arithmetic returns `{overflow, value}` and therefore
requires `-freestanding-max-record-fields 2` or higher. Bit-ceiling overflow
and failed runtime assertions trap; the profile does not make them recoverable.
`sizeOf`, `alignOf` and record-field `offsetOf` query target C++ layouts;
their queried types must satisfy the same scalar/aggregate caps as runtime
values. `staticAssert` checks constant and layout conditions during native
compilation. Equal-width integer/byte-array `bitCast` uses native byte order,
while `toBytesLE`/`toBytesBE` and `fromBytesLE`/`fromBytesBE` use explicit
byte order. Byte-array results require an array-element cap.
The compiler rejects string values, native binding catalogs, generics and
operations outside this subset, including dead functions.
The resulting KIR has no hosted memory metadata.

Fixed arrays are opt-in with `-freestanding-max-array-elements N`. Each
contiguous array chain may have at most `N` flattened element slots, including
nested arrays; a record occupies one slot at its array level. Values can be
copied, passed, returned, constructed from literals and accessed with checked indices;
rank-one elements can be assigned or updated with integer compound operators.
`len`, fixed-array `repeat`, `slice`, `flat` and fixed-shape `toSpliced` are supported.
Splice bounds use pure compile-time expressions; input, inserted values and
result all satisfy the same nonallocating type/cap checks, including empty
results and complete deletion. Value-based
`includes`, `indexOf` and `lastIndexOf` also accept bounded scalar/nested-array/
record elements, including optional `int64` relative starts. Input and needle
values must independently satisfy the same nonallocating profile and caps;
empty searches do not admit strings or callbacks. Search loops perform at most
the fixed input length's number of equality checks. They are not counted by
the source-loop iteration guard and do not establish a total execution bound.
Builder bounds
and flatten depth are [compile-time integer expressions](cpp-constant-bounds.md).
The cap applies to inputs and intermediate values as well as results; an empty
or small result cannot hide an over-budget or owned source. Generated builder
loops are bounded by the array shapes, not the source-loop iteration counter.
The default `N=0` rejects arrays. Owned values and
callbacks remain excluded.
This per-value element cap is not a bound on total stack use or execution time.

Records are separately opt-in with `-freestanding-max-record-fields N`.
The cap counts leaf scalar fields through nested records and array fields.
Records can be constructed, copied, passed, returned, read and updated through
field paths, including integer compound updates. The default `N=0` rejects
records. With both caps set, arrays of records and records with array fields
are admitted; nested field/index writes are checked.
Owned and callback fields remain excluded. These are per-value caps, not a
total stack budget.

`-freestanding-max-call-depth N` bounds direct source-function call chains,
counting the starting function as one level. When set, the checker examines
every function, including otherwise unused functions, and rejects recursion
and chains longer than `N`. This does not bound loop iterations, compiler
helpers, native stack bytes or worst-case execution time. The default `N=0`
does not impose a call-depth limit.

`-freestanding-max-loop-iterations N` optionally caps entries into each source
loop body during one activation of that loop. The generated code traps before
entering the body for the `N+1`th time. A `continue` in a `for` loop still runs
its update and condition before the next body entry; a false final condition
does not consume a body entry. Nested loops have separate counters, and each
new activation resets its own counter. The default `N=0` adds no guard. This
cap does not bound work in a condition, update or body, or provide a total
execution-time/WCET guarantee.

Loop-budget regression tests execute the normal production code at the exact
cap. Excess-entry tests instead observe the injected guard's terminal action
through test-local KIR returns, preserving its condition, position and counter
without deliberately faulting a host process. A pre-condition-placement negative
control detects counting the final lowered-for exit check as a body entry.
This does not change the production fail-stop policy; see the
[verification results](kenbi-compiler-verification.md#non-faulting-loop-budget-boundary-verification).

For example:

```ts
function Mix(x: int64): int64 {
  let n = int64(0);
  let value = x;
  while (n < 4) {
    if (n % 2 == 0) { value = value + 7; }
    else { value = value - 3; }
    n = n + 1;
  }
  return value;
}
function result(): int64 { return Mix(42); }
```

From the project directory, provide the path to a Kenbi-checked frontend:

```sh
go run -buildvcs=false ./tools/kir-source \
  -frontend <path-to-checked-frontend> -freestanding \
  -freestanding-max-array-elements 3 -emit cpp \
  program.kirsrc > program.cpp
```

Add `-freestanding-max-call-depth 4` to reject recursive or longer direct
source call chains during this build.
Add `-freestanding-max-loop-iterations 4` to trap before a fifth body entry
for each loop activation. This is a runtime guard, not a compile-time proof
that a loop terminates within four iterations.

For an ELF/x86-64 build of the example above, audit the actual relocatable
object before linking:

```sh
clang++ -std=c++20 -ffreestanding -fno-builtin -fno-stack-protector \
  -fstack-usage \
  -fno-exceptions -fno-rtti -O2 -c program.cpp -o program.o
go run -buildvcs=false ./tools/kir-audit \
  -machine EM_X86_64 -entry source_fn_1 \
  -stack-usage program.su -max-stack-frame-bytes 4096 program.o
```

`source_fn_1` is the exported `result` symbol for this two-function example;
use the actual entry symbol from the emitted KIR for other programs. The
auditor requires a relocatable ELF object of the declared machine, the global
entry function, no undefined symbols and no nonempty writable allocated
sections (including data, BSS and static-initializer arrays). It emits JSON
section-size evidence on success. With both stack options, it also checks
every compiler-reported function frame against a positive byte limit and
rejects dynamic or unrecognized stack-usage rows. Supply the `.su` sidecar
from the same target compilation as the audited object; `4096` is an example
budget, not a platform recommendation. This is a per-function static-frame
limit, not a bound on the sum along a call path or on interrupt/linked-object
stack use. Run the audit for every object in the actual
target build; the source profile does not invoke it automatically. ELF and
machine identity checks do not validate linker scripts, MMIO contracts,
total native stack use or worst-case execution time.

For record values, add `-freestanding-max-record-fields 3` and use a type
such as `type Point={x:int64,y:int64};`. For mixed values, both caps are
required; for example `type Bag={rows:[2]Point,bias:int64};` needs an array
cap of at least 2 and a record cap of at least 5.

The same options with `-emit kir` emit the checked IR. This profile emits a
C++ translation unit; the demonstrated scalar `result` uses a C ABI entry.
It does not emit an executable `main`, package firmware or select a board.
Library mode, executable wrapper mode and foreign binding catalogs are
rejected under `-freestanding`.

The source checker rules out implicit owned values in this subset. The target
build still has to compile with suitable freestanding flags and audit the
resulting object for target dependencies and static storage. The integration
test compiles one representative source program with Clang's freestanding
flags, audits its uninstrumented object and compares 203 inputs with
handwritten Go across
O0, O2, ASan/UBSan, LSan and Valgrind. Bounded-array, record, mixed-aggregate,
switch, conditional-selection, bit-operation, overflow-arithmetic and layout/
byte-conversion programs are checked the same way. An additional instrumented
for/while regression checks the exact loop cap against handwritten Go, with
an over-cap trap. Those
object-level results apply to the tested programs and target toolchain; they
are not a whole-language, cross-target or worst-case execution-time guarantee.

The fuller freestanding build profile and target audit remain future work.
Automatic resource ownership, fixed-capacity strings, MMIO and verified
driver-facing pointer contracts are separate requirements.
