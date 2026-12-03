# Immediate method callbacks in array APIs

Array algorithms accept an immediate source class or extension method reference.
The receiver becomes one independent value snapshot for the synchronous call.
No escaping closure object or user-managed lifetime is introduced.

```typescript
class Operations {
  marker: int64;
  identity<T>(value: T): T { return value; }
  duplicate<T>(value: T): [2]T { return [value, value]; }
  sum(total: int64, value: int64): int64 { return total + value; }
  sum(total: string, value: string): string { return total + value; }
}
const operations = new Operations(0);
const values: Array<int64> = [7, 14];
const copies = map(values, operations.identity);
const total = reduce(flatMap(copies, operations.duplicate), operations.sum, 0);
```

The [executable example](../examples/array-method-callbacks.kirsrc) returns 42.
The existing fixed/owning array algorithms retain their element, index, callback
result and non-null requirements. Source extension imports/reexports retain
ordinary method visibility and shadowing rules. Builtin collection methods and
foreign/native method bindings are not automatically converted into adapters.

## Selection and evaluation

[Generic deduction](cpp-array-callback-inference.md) combines receiver type,
input element/index and reduction seed evidence. Explicit type prefixes and
fully selected explicit/default arguments retain their existing policy.
[Ordinary overload selection](cpp-array-callback-overloads.md) uses exact visible
operand types after accounting for the receiver environment prefix. Result
context and declaration order do not resolve ambiguous candidates. Saved typed
bound declarations remain available when an explicit function annotation is
needed. [Generic method overload groups](cpp-method-overload-inference.md)
also support exact operand-based selection in immediate array callback positions;
ordinary calls and saved overloaded method values retain their separate rules.

For `reduce(input(), makeReceiver().method, seed())`, runtime evaluation remains:

1. Evaluate and snapshot the input.
2. Evaluate and snapshot the receiver once.
3. Evaluate the eager seed once.
4. Invoke the selected method with that receiver snapshot and each element.

Receiver and seed evaluation also occur for empty input; method bodies do not.
The snapshot is independent of the original value. Each ordinary by-value
method invocation retains existing value semantics, including private parameter
writes. This does not introduce shared mutable captures or reference identity.
Owning strings/containers may still allocate when copied; no zero-copy or
bounded-memory guarantee is added.

Function-valued record fields and class getters take precedence over extension
method lookup. They remain ordinary expressions with their existing nullable
callback/fallback checks. The compiler does not reinterpret a getter as a named
method or replay its receiver expression. Noncopyable owner/reference/native
capabilities cannot become this receiver snapshot. Unsupported rest method
values need an explicit source adapter; fixed candidates can still participate
in an otherwise ordinary mixed fixed/rest method group.

This lowering is limited to immediate array callback positions and existing
saved bound-callable rules. General escaping environments, mutable class
receivers, lifetime annotations, arbitrary native method capture and runtime
polymorphic values remain separate work. No KIR opcode, allocation mode, public
native template ABI or manual memory operation is added.

See [verification evidence](verification/array-method-callbacks.md).

Owning source classes have a separate
[borrowed callback path](cpp-borrowed-callback-inference.md). Direct generic
methods infer closed types there too, while retaining the original stable
receiver and its checked readonly or mutable borrow.
