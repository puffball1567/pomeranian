# Native consuming class arguments

Native class arguments support exact by-value `T`, rvalue-reference `T&&` and
const-rvalue-reference `const T&&` signatures in addition to the existing lvalue
reference profiles. All three consuming forms invalidate the source binding;
callers use ordinary imports and ownership inference.

```ts
import cpp { Make, Take, TakeRvalue, TakeConst } from "parcel";
type Parcel = CppObject<"parcel.hpp", "example::Parcel">;

function Finish(parcel: Parcel): uint64 {
  return Take(parcel);
}

function result(): int64 {
  const first = Make(uint64(20));
  const second = Make(uint64(21));
  const third = Make(uint64(1));
  return int64(Finish(first) + TakeRvalue(second) + TakeConst(third));
}
```

See the [complete example](../examples/native-consuming-arguments/main.kirsrc).
Reading, borrowing or consuming any of these bindings again rejects. Source
helpers infer consumption through calls. A const source binding can transfer its
owner; constness still prevents ordinary mutable borrowing/rebinding.

## Shared contract policy

`kir.NativeObjectArgumentOwnership` defines the native class passing contract
used by discovery, ownership inference and validation:

| Native argument | `parameterPassing` | Language ownership |
| --- | --- | --- |
| `const T&` | `const-ref` | Read-only borrow |
| `T&` | `ref` | Mutable borrow |
| `T` | `value` | Consume |
| `T&&` | `rvalue-ref` | Consume |
| `const T&&` | `const-rvalue-ref` | Consume |

Native class arguments require explicit modes. Free/static functions,
constructors, factories and member calls use the same mapping. Member lists
retain the leading `receiver`. Scalar modes keep their existing behavior;
scalar rvalue references are separate work.

Exact native argument types enter free/member-pointer casts. Constructor checks
use the actual argument category (`T&&` or `const T&&`) and let C++ perform
constructor overload resolution. The ordinary automatic-owner nothrow
move/assignment/destruction requirements remain in force.

## Storage, moves and lifetime

A native argument adapter accepts the existing language wrapper through an
rvalue reference, then passes its underlying object in the selected native
category. It does not first move that object into an additional wrapper value.
A by-value native parameter therefore performs its normal C++ construction;
a native `T&&`/`const T&&` parameter binds to the original underlying object.

Consumption is a compile-time restriction on subsequent source use. It does not
invent a native move or force destruction merely because a C++ rvalue reference
was formed. C++ preserves the object's actual state and scope/full-expression
lifetime. A native callee may move its fields or only observe them. The caller's
wrapper remains responsible for its actual native member's automatic destruction,
including a valid moved-from member. Returned owner values use existing direct
prvalue initialization and independent ownership rules.

Ordinary source function parameters and consuming native receivers retain their
existing owned-by-value wrapper ABI. This argument-only adapter rule introduces
no wrapper state flag, heap box, reference count or manual release operation.
Class-defined moves, payload allocations and clone costs still apply.

## Alias and boundary requirements

Repeated consumption and conflicting borrow/consume arguments within one
expression reject. Callers can reinitialize a writable consumed binding using
the existing owner-result replacement rules. Const-rvalue passing still consumes;
it does not allow the source to remain usable.

Native calls require reviewed, stateful, nonthrowing and nonescaping contracts.
They may transfer resources through owned native values, but must not retain
references to argument wrapper/native object storage beyond the declared call.
Reference-valued results and retained borrows need separate lifetime contracts.

Clang discovery recognizes all five ordinary class argument forms, including
reference aliases and const-class aliases from other namespaces. Special copy/
move constructors remain part of automatic ownership rather than separately
callable imports. Value/rvalue arguments of other native classes can feed public
constructors. Class-template discovery, volatile arguments, general source
reference variables and public native-owner ABI remain separate work.

See [verification](verification/native-consuming-arguments.md).
