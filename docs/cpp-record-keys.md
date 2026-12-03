# Static record bracket keys

String-literal bracket selectors are equivalent to named field selectors:

```ts
let item = { count: 1, child: { values: [2, 3] } };
item["count"] += 4;
item['child']["values"][0] = 9;
assert(item.count == 5);
```

Reads, assignment, integer compound updates, prefix/postfix increment and
decrement, boolean short-circuit updates and string concatenation updates
use the existing field operations. Callable fields can be invoked through
brackets, including checked nullable callbacks. Bracket and dot selectors
can be mixed with checked fixed-array indices. Each source, index and
right-hand side retains the existing single-evaluation and sequencing rules.

The selector must be a string literal (parentheses are permitted). Single
and double quotes and supported string escapes are decoded before field
validation. The decoded name must satisfy the existing record identifier
rules. Unknown fields, invalid names, non-record receivers and writes through
const bindings are rejected. String variables, computed strings and dynamic
property dictionaries are not supported, even when a variable is const.
Numeric brackets continue to denote array or byte-string indexing.

## Quoted field declarations and patterns

The same spelling is supported in record literals, inline record types, type
aliases and renamed destructuring fields (including parameter patterns):

```ts
type Item = { "value": int64; 'rows': [2]int64 };
const item: Item = { "value": 1, 'rows': [2, 3] };
const { "value": count, 'rows': [first, ...tail] } = item;
```

Quoted names require an explicit colon and value, type or binding pattern;
they do not provide a quoted shorthand binding. Single/double quotes and
escapes normalize to the same field identity as an unquoted name. Therefore
`{ value: 1, "value": 2 }` is a duplicate-field error, and quoted names do
not bypass identifier restrictions or enable arbitrary JSON object keys.
Existing spread overrides, record-rest exclusion and structural type matching
operate on those normalized identities. Quoted keys themselves have no
runtime representation or allocation.

`record_quoted_test.go` covers handwritten Go result comparison, quoted type
aliases and signatures, nested patterns, reassignment, callbacks, spread/rest,
independent copies, escapes and invalid/duplicate names.

Bracket keys lower directly to the same KIR field operations as dot keys.
They introduce no runtime string allocation, lookup table, object identity
or change to record value-copy semantics. A key alone does not require
hosted string memory support.

`record_keys_test.go` covers handwritten Go result comparison at two
optimization levels, mixed paths, callbacks, escapes, value-copy isolation,
short-circuiting, rejected programs, single evaluation and runtime traps.
The compiler memory workload includes the same source, and generated-code
memory tests exercise bracket updates of owning strings in nested records.
