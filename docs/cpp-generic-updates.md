# Generic aggregate updates and overflow arithmetic

Constrained numeric functions can update fixed-array elements and local record
fields, including mixed paths through nested arrays and records.

```ts
function adjusted<T extends number>(left: T, right: T): T {
  let state = { values: [left, right] }
  state.values[0] += state.values[1]
  return state.values[0]
}

function boundedAdd<T extends integer>(left: T, right: T): T {
  const checked = checkedAdd(left, right)
  return checked.overflow ? saturatingAdd(left, right) : checked.value
}

function result(): int64 {
  return boundedAdd(adjusted(18, 2), 22)
}
```

`number` and `floating` parameters permit `+=`, `-=`, `*=` and `/=` on these
paths. Integer, signedInteger and unsignedInteger parameters also permit `%=`
and the existing bitwise/shift compound operators. The RHS must have the same
type, except a shift count may have another admitted integer type. Numeric
operators retain the existing [integer and floating rules](cpp-numeric-generics.md).

An unconstrained, comparable or merely ordered parameter does not prove the
required arithmetic capability. Its aggregate update is rejected even if the
only current call uses an integer. Const roots, incompatible RHS types,
invalid paths and negative constant shift counts remain rejected. These
changes do not introduce dynamic-container compound updates or implicit numeric
literal conversion. [Generic record parameter/result signatures](cpp-generic-records.md)
separately support constrained copyable fields.

## Checked and saturating operations

`checkedAdd`, `checkedSub` and `checkedMul` accept matching integer-constrained
operands and return the ordinary `{ overflow: boolean, value: T }` local value.
The value wraps to the integer width; overflow reports whether the mathematical
result fits that type. `saturatingAdd`, `saturatingSub` and `saturatingMul` return
the mathematical result clamped to that type's minimum/maximum.

These six operations require `integer`, `signedInteger` or `unsignedInteger`.
`number` may be floating and therefore does not supply the necessary proof.
No generic record signature is required to inspect the local checked result.
Saturation chooses signedness with C++ `if constexpr` when the generic type is
instantiated, including the different unsigned-subtraction lower bound and
signed-multiplication sign rules. It never performs overflowing signed C++
arithmetic to decide overflow or a clamp endpoint.

KIR validation receives the enclosing function's constraints for updates and
overflow operations. The context-free validation entry points continue to
reject symbolic types without that proof. No opcode, runtime type dictionary,
manual lifetime operation or ownership exemption is added.

## Values and evaluation order

Fixed arrays and local records retain automatic value ownership and independent
copies. Updating a copied nested field does not modify the original value.
Fixed-array parameters are value snapshots: updating the parameter also leaves
the caller's array unchanged, as demonstrated by the runnable example.
Selectors are evaluated once in order, followed by the RHS; the checked target
is then accessed and updated through the existing address-preserving lowering.
Operand snapshots preserve the established arithmetic-call ordering. No whole
aggregate is copied merely to find an indexed field.

The native trace fixture checks two generic index selectors and a generic RHS
as trace 123, exactly three calls, for both indexed and mixed-field updates.
Checked/saturating wrappers check ordered call actuals as trace 12, exactly two
calls. Unreached branches make no calls. These results are compared with a
handwritten Go trace model.

## Verification

`TestCPPFrontendGenericUpdates` compares 1,280 input pairs across ten numeric
types. Each integer type exposes 41 complete values and six flags through
general/signed/unsigned constraints; each float width exposes 26 values through
number/floating constraints. Handwritten Go models nested updates and value
copies; arbitrary-precision Go arithmetic independently computes overflow and
saturation. Float NaN outputs are compared by classification, and every
non-NaN result bit is compared directly.

The suite requests Clang O0/O2 UBSan, GCC UBSan, ASan/UBSan, LSan subject to an
independent runtime control and full Valgrind. Twenty accepted/rejected source
inputs receive separate compiler memory checks. Runtime integer divisors are
guarded and shift counts stay nonnegative; no intentional native crash is used
as evidence. See [executed verification](koichiro-compiler-verification.md).
