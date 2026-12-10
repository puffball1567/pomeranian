# Native C++ types across source modules

Source modules can publish scoped native enum aliases and standalone native
owner aliases. This lets a library wrap C++ once and expose typed Pomeranian
functions without repeating its native type spellings in every consumer.

```ts
// types.kirsrc
export type Mode = CppEnum<"device.hpp", "devices::Mode", uint8>
export type Device = CppObject<"device.hpp", "devices::Device">
```

```ts
// device.kirsrc
import type { Mode, Device } from "./types.kirsrc"
import cpp { Create, Read, Set, Ready } from "devices"

export function create(): Device {
  return Create(enumFromValue<Mode>(uint8(0)))
}

export function ready(device: Device): void {
  Set(device, Ready())
}

export function status(device: Device): int64 {
  switch (Read(device)) {
    case Ready(): return 42
    default: return 0
  }
}
```

```ts
// api.kirsrc
export type { Mode, Device } from "./types.kirsrc"
export { create, ready, status } from "./device.kirsrc"

// main.kirsrc
import type * as Types from "./api.kirsrc"
import { create, ready, status } from "./api.kirsrc"

function result(): int64 {
  let device: Types.Device = create()
  ready(device)
  return status(device)
}
```

The [runnable example](../examples/native-enum-objects/main.kirsrc) includes the
native header and reviewed discovery selection plan. Construction, mutable
borrowing, observation, transfer and final cleanup keep the existing automatic
ownership rules across source wrapper calls. An alias does not copy an owner,
relax constness or make a transferred value usable again. Callers do not add
manual releases or lifetime annotations.

## Supported publication shapes

- A `CppEnum` alias preserves its header, qualified native symbol and exact
  underlying integer representation. Enum fixed arrays, structural records and
  supported value-only callback signatures can be published recursively.
- A `CppObject` alias can be published as a standalone type. The native class
  still needs the existing move-only, nonthrowing construction/move/destruction
  and reviewed binding contracts before it can be used.
- Named imports, local export lists, named re-exports, type-only wildcard
  forwarding, canonical diamonds and type-namespace views use the existing
  origin/visibility rules. Two paths to the same declaration coalesce; distinct
  declarations exporting the same name remain ambiguous even if their type
  spellings happen to match.

Aliases introduce no runtime type object, namespace object, constructor,
allocation or KIR schema change. Concrete canonical types reach KIR checking and
C++ emission. Type-only imports create no runtime values, and native aliases
cannot be called as constructors or ordinary numeric conversions. Native
construction uses the reviewed import; enum conversion uses `enumFromValue`.

An enum with a different native identity is still a different type despite an
equal integer width. Renaming an alias does not change its native identity.
The existing generated C++ representation/type-trait/comparison checks apply
when a type is used in emitted signatures or values. Merely publishing an
otherwise-unused alias does not validate an arbitrary unselected C++ header.

## Boundaries

This is source-module publication, not native public type ABI. A source wrapper
may return a native owner to another source module, but a public C/C++ library
signature still has to satisfy its existing ABI profile. Export explicit
supported values at that boundary; native enum/owner public ABI remains closed.

Native owners embedded in exported structural/callback aliases are outside
this profile. General `Box`/reference/source-class aliases, generic/recursive
aliases, arbitrary native layouts and retaining native references are not
enabled. Ordinary storage/callback restrictions and the 32-level exported-type
nesting limit remain in force. Type publication does not infer native effects,
non-retention or Koichiro proof and does not add a freestanding native type profile.

See [verification](verification/native-type-modules.md) for the 33-alias,
nine-module corpus, handwritten Go comparisons, rejected programs, native ABI
boundaries and memory-check results.
