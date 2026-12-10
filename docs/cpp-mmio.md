# Fixed-address device registers

Pomeranian supports volatile reads and writes to fixed device-register
addresses in its Linux x86_64 freestanding object profile. Select
`uint8`, `uint16`, `uint32` or `uint64` to set the access width. The address
must be a nonzero, naturally aligned integer literal below `2^63`. A write
accepts a value of the selected type.

```ts
function result(): uint32 {
  mmioWrite<uint32>(0x40001000, 42);
  return mmioRead<uint32>(0x40001004);
}
```

Build the example as an object file with its accompanying register map.
The example addresses are for testing and do not describe a board.

```sh
pomec build -c -freestanding \
  -mmio-map examples/freestanding-mmio/registers.json \
  -mmio-assumption example.device \
  -o device.o examples/freestanding-mmio/main.pome
```

The map is a [Koichiro protocol document](https://github.com/puffball1567/koichiro/blob/9de7dfb22eed1777076e42e82f651ec46b91fd25/docs/configured_mmio.md).
Its assumption identifies the board layout the caller accepts. In the example,
`CONTROL` is write-only and reserves the high 24 bits as zero. `STATUS` is
read-only. Koichiro checks each operation's address, width, direction and applicable
bit rules before native compilation. A runtime write value is allowed when
Koichiro can verify the write without knowing its value. For example, a register
with reserved bits can require a known constant. Unverified accesses and
violations fail the build.

Each distinct access generates a small C function containing the volatile
operation. The C++ core calls that function. Configured Koichiro checks the C unit,
and the native compiler builds it alongside the checked C++ core. The driver
combines the objects and audits the resulting ELF object for unresolved symbols
and writable static storage before publishing it. MMIO is available through
this object build path.

The target firmware supplies startup code, memory mappings and hardware
configuration. Register maps are trusted descriptions of the target. Bus
ordering, barriers, indirect register addresses, compound read-modify-write
operations and DMA are outside this interface. See the
[verification record](verification/mmio.md) for the scope of the host tests.
