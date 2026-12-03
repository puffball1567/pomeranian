# Runtime primitives for generated P1 Nim modules.

const
  goTargetBoundedContainers* {.booldefine.} = false
  goTargetFixedArena* {.booldefine.} = false
  goTargetMaxSliceBytes* {.intdefine.} = high(int)
  goTargetMaxMapEntries* {.intdefine.} = high(int)
  goTargetMaxObjects* {.intdefine.} = high(int)
  goTargetAllowAllocationAfterInit* {.booldefine.} = true

when not goTargetBoundedContainers:
  import std/tables

when goTargetFixedArena:
  {.compile: "go_target_arena.c".}
  proc goTargetArenaFreezeNative() {.importc: "go_target_arena_freeze", raises: [].}
  proc goTargetArenaCapacityNative(): csize_t {.importc: "go_target_arena_capacity", raises: [].}
  proc goTargetArenaLiveBytesNative(): csize_t {.importc: "go_target_arena_live_bytes", raises: [].}
  proc goTargetArenaHighWaterBytesNative(): csize_t {.importc: "go_target_arena_high_water_bytes", raises: [].}
  proc goTargetArenaLiveAllocationsNative(): csize_t {.importc: "go_target_arena_live_allocations", raises: [].}
  proc goTargetArenaHighWaterAllocationsNative(): csize_t {.importc: "go_target_arena_high_water_allocations", raises: [].}
  proc goTargetArenaIsFrozenNative(): cint {.importc: "go_target_arena_is_frozen", raises: [].}

type
  GoSliceStorage[T] = object
    when goTargetBoundedContainers:
      data: array[goTargetMaxSliceBytes, T]
    else:
      data: seq[T]

  GoSlice*[T] = object
    storage: ref GoSliceStorage[T]
    start: int
    length: int
    capacity: int
  GoArrayView*[N: static[int], T] = object
    storage: ref GoSliceStorage[T]
    start: int

  GoMapStorage[K, V] = object
    when goTargetBoundedContainers:
      keys: array[goTargetMaxMapEntries, K]
      values: array[goTargetMaxMapEntries, V]
      used: array[goTargetMaxMapEntries, bool]
      length: int
    else:
      table: Table[K, V]

  GoMap*[K, V] = object
    storage: ref GoMapStorage[K, V]

  ExportHandleSlot[T] = object
    generation: uint32
    value: ref T

  ExportHandleArena*[T] = object
    id: uint16
    when goTargetBoundedContainers:
      slots: array[goTargetMaxObjects, ExportHandleSlot[T]]
      slotCount: int
      free: array[goTargetMaxObjects, uint32]
      freeCount: int
    else:
      slots: seq[ExportHandleSlot[T]]
      free: seq[uint32]

  WeakID* = object
    arena*: uint32
    slot*: uint32
    generation*: uint32

  WeakSlot = object
    generation: uint32
    value: pointer

  WeakArena* = object
    id: uint32
    when goTargetBoundedContainers:
      slots: array[goTargetMaxObjects, WeakSlot]
      slotCount: int
      free: array[goTargetMaxObjects, uint32]
      freeCount: int
    else:
      slots: seq[WeakSlot]
      free: seq[uint32]

  ReleaseProc* = proc(value: pointer): bool {.nimcall.}

  OpaqueHandleObj = object
    value: pointer
    release: ReleaseProc

  OpaqueHandle* = ref OpaqueHandleObj

  GoTargetArenaStats* = object
    capacityBytes*: uint64
    liveBytes*: uint64
    highWaterBytes*: uint64
    liveAllocations*: uint64
    highWaterAllocations*: uint64
    frozen*: bool

const
  exportHandlePartMask = 0x00ff_ffff'u64
  exportHandleMaxGeneration = uint32(exportHandlePartMask)
  exportHandleMaxSlots = uint32(exportHandlePartMask)

var goTargetAllocationsFrozen: bool

proc goTargetAllocationsAreFrozen*(): bool =
  return goTargetAllocationsFrozen

proc goTargetArenaStats*(): GoTargetArenaStats =
  when goTargetFixedArena:
    result.capacityBytes = uint64(goTargetArenaCapacityNative())
    result.liveBytes = uint64(goTargetArenaLiveBytesNative())
    result.highWaterBytes = uint64(goTargetArenaHighWaterBytesNative())
    result.liveAllocations = uint64(goTargetArenaLiveAllocationsNative())
    result.highWaterAllocations = uint64(goTargetArenaHighWaterAllocationsNative())
    result.frozen = goTargetArenaIsFrozenNative() != 0

proc freezeGoTargetAllocations*() =
  when goTargetFixedArena:
    goTargetArenaFreezeNative()
  when goTargetBoundedContainers and not goTargetAllowAllocationAfterInit:
    goTargetAllocationsFrozen = true

proc ensureGoTargetAllocationAllowed*() =
  when goTargetBoundedContainers and not goTargetAllowAllocationAfterInit:
    if goTargetAllocationsFrozen:
      raise newException(ValueError, "target allocation is frozen after init")

when goTargetBoundedContainers:
  proc boundedGoMapIndex[K, V](storage: ref GoMapStorage[K, V]; key: K): int =
    for index in 0 ..< goTargetMaxMapEntries:
      if storage.used[index] and storage.keys[index] == key:
        return index
    return -1

  proc boundedGoMapFreeIndex[K, V](storage: ref GoMapStorage[K, V]): int =
    for index in 0 ..< goTargetMaxMapEntries:
      if not storage.used[index]:
        return index
    return -1

proc makeGoMap*[K, V](size: int): GoMap[K, V] =
  let initialSize = (if size > 0: size else: 0)
  if initialSize > goTargetMaxMapEntries:
    raise newException(ValueError, "Go map size hint exceeds target maxMapEntries")
  ensureGoTargetAllocationAllowed()
  new(result.storage)
  when not goTargetBoundedContainers:
    result.storage.table = initTable[K, V](initialSize)

proc makeGoMap*[K, V](): GoMap[K, V] = makeGoMap[K, V](0)

proc lenGoMap*[K, V](value: GoMap[K, V]): int =
  if not value.storage.isNil:
    when goTargetBoundedContainers:
      return value.storage.length
    else:
      return value.storage.table.len

proc isNilGoMap*[K, V](value: GoMap[K, V]): bool = value.storage.isNil

proc `[]`*[K, V](value: GoMap[K, V]; key: K): V =
  if not value.storage.isNil:
    when goTargetBoundedContainers:
      let index = boundedGoMapIndex(value.storage, key)
      if index >= 0:
        return value.storage.values[index]
    else:
      if value.storage.table.hasKey(key):
        return value.storage.table[key]

proc lookupGoMap*[K, V](value: GoMap[K, V]; key: K): tuple[f0: V, f1: bool] =
  if not value.storage.isNil:
    when goTargetBoundedContainers:
      let index = boundedGoMapIndex(value.storage, key)
      if index >= 0:
        result.f0 = value.storage.values[index]
        result.f1 = true
    else:
      if value.storage.table.hasKey(key):
        result.f0 = value.storage.table[key]
        result.f1 = true

proc `[]=`*[K, V](value: GoMap[K, V]; key: K; item: V) =
  if value.storage.isNil:
    raise newException(ValueError, "assignment to nil Go map")
  when goTargetBoundedContainers:
    var index = boundedGoMapIndex(value.storage, key)
    if index < 0:
      index = boundedGoMapFreeIndex(value.storage)
      if index < 0:
        raise newException(ValueError, "Go map exceeds target maxMapEntries")
      value.storage.keys[index] = key
      value.storage.used[index] = true
      value.storage.length += 1
    value.storage.values[index] = item
  else:
    if not value.storage.table.hasKey(key) and
        value.storage.table.len >= goTargetMaxMapEntries:
      raise newException(ValueError, "Go map exceeds target maxMapEntries")
    value.storage.table[key] = item

proc deleteGoMap*[K, V](value: GoMap[K, V]; key: K) =
  if not value.storage.isNil:
    when goTargetBoundedContainers:
      let index = boundedGoMapIndex(value.storage, key)
      if index >= 0:
        value.storage.keys[index] = default(K)
        value.storage.values[index] = default(V)
        value.storage.used[index] = false
        value.storage.length -= 1
    else:
      value.storage.table.del(key)

proc clearGoMap*[K, V](value: GoMap[K, V]) =
  if not value.storage.isNil:
    when goTargetBoundedContainers:
      for index in 0 ..< goTargetMaxMapEntries:
        if value.storage.used[index]:
          value.storage.keys[index] = default(K)
          value.storage.values[index] = default(V)
          value.storage.used[index] = false
      value.storage.length = 0
    else:
      value.storage.table.clear()

iterator pairsGoMap*[K, V](value: GoMap[K, V]): tuple[key: K, item: V] =
  if not value.storage.isNil:
    when goTargetBoundedContainers:
      for index in 0 ..< goTargetMaxMapEntries:
        if value.storage.used[index]:
          yield (value.storage.keys[index], value.storage.values[index])
    else:
      for key, item in value.storage.table.pairs:
        yield (key, item)

proc cloneGoMap*[K, V](value: GoMap[K, V]): GoMap[K, V] =
  if value.storage.isNil:
    return
  result = makeGoMap[K, V]()
  for key, item in pairsGoMap(value):
    result[key] = item

proc initExportHandleArena*[T](id: uint16): ExportHandleArena[T] =
  assert id != 0'u16
  result.id = id

proc registerExportHandle*[T](arena: var ExportHandleArena[T]; value: ref T): uint64 =
  if value == nil:
    return 0'u64
  when goTargetBoundedContainers and not goTargetAllowAllocationAfterInit:
    if goTargetAllocationsFrozen:
      return 0'u64
  var slot: uint32
  when goTargetBoundedContainers:
    if arena.freeCount != 0:
      arena.freeCount -= 1
      slot = arena.free[arena.freeCount]
    else:
      if arena.slotCount >= goTargetMaxObjects or
          uint32(arena.slotCount) >= exportHandleMaxSlots:
        return 0'u64
      slot = uint32(arena.slotCount)
      arena.slotCount += 1
      arena.slots[int(slot)].generation = 1'u32
  else:
    if arena.free.len != 0:
      slot = arena.free.pop()
    else:
      if uint32(arena.slots.len) >= exportHandleMaxSlots:
        return 0'u64
      slot = uint32(arena.slots.len)
      arena.slots.add ExportHandleSlot[T](generation: 1'u32)
  arena.slots[int(slot)].value = value
  let generation = arena.slots[int(slot)].generation
  return (uint64(arena.id) shl 48) or
    (uint64(generation) shl 24) or uint64(slot + 1'u32)

proc resolveExportHandle*[T](arena: ExportHandleArena[T]; handle: uint64): ref T =
  if handle == 0'u64 or uint16(handle shr 48) != arena.id:
    return nil
  let encodedSlot = uint32(handle and exportHandlePartMask)
  let generation = uint32((handle shr 24) and exportHandlePartMask)
  if encodedSlot == 0'u32 or generation == 0'u32:
    return nil
  let slot = encodedSlot - 1'u32
  when goTargetBoundedContainers:
    if slot >= uint32(arena.slotCount):
      return nil
  else:
    if slot >= uint32(arena.slots.len):
      return nil
  if arena.slots[int(slot)].generation != generation:
    return nil
  return arena.slots[int(slot)].value

proc releaseExportHandle*[T](arena: var ExportHandleArena[T]; handle: uint64): bool =
  if handle == 0'u64 or uint16(handle shr 48) != arena.id:
    return false
  let encodedSlot = uint32(handle and exportHandlePartMask)
  let generation = uint32((handle shr 24) and exportHandlePartMask)
  if encodedSlot == 0'u32 or generation == 0'u32:
    return false
  let slot = encodedSlot - 1'u32
  when goTargetBoundedContainers:
    if slot >= uint32(arena.slotCount):
      return false
  else:
    if slot >= uint32(arena.slots.len):
      return false
  if arena.slots[int(slot)].generation != generation or
      arena.slots[int(slot)].value == nil:
    return false
  arena.slots[int(slot)].value = nil
  if generation == exportHandleMaxGeneration:
    arena.slots[int(slot)].generation = 0'u32
  else:
    arena.slots[int(slot)].generation = generation + 1'u32
    when goTargetBoundedContainers:
      assert arena.freeCount < goTargetMaxObjects
      arena.free[arena.freeCount] = slot
      arena.freeCount += 1
    else:
      arena.free.add slot
  return true

proc makeGoSlice*[T](length: int; capacity: int): GoSlice[T] =
  if length < 0 or capacity < length:
    raise newException(ValueError, "invalid Go slice length or capacity")
  if capacity > goTargetMaxSliceBytes:
    raise newException(ValueError, "Go byte slice exceeds target maxSliceBytes")
  ensureGoTargetAllocationAllowed()
  new(result.storage)
  when not goTargetBoundedContainers:
    result.storage.data = newSeq[T](capacity)
  result.length = length
  result.capacity = capacity

proc makeGoSlice*[T](length: int): GoSlice[T] =
  return makeGoSlice[T](length, length)

proc lenGoSlice*[T](value: GoSlice[T]): int = value.length
proc capGoSlice*[T](value: GoSlice[T]): int = value.capacity
proc isNilGoSlice*[T](value: GoSlice[T]): bool = value.storage == nil

proc clearGoSlice*[T](value: GoSlice[T]) =
  if value.storage != nil:
    for index in 0 ..< value.length:
      value.storage.data[value.start + index] = default(T)

proc copyGoSlice*[T](destination, source: GoSlice[T]): int =
  result = min(destination.length, source.length)
  if result <= 0:
    return
  if destination.storage == source.storage and
      destination.start > source.start and
      destination.start < source.start + result:
    var index = result
    while index > 0:
      dec index
      destination.storage.data[destination.start + index] =
        source.storage.data[source.start + index]
  else:
    for index in 0 ..< result:
      destination.storage.data[destination.start + index] =
        source.storage.data[source.start + index]

proc copyGoString*(destination: GoSlice[uint8], source: string): int =
  result = min(destination.length, source.len)
  if result <= 0:
    return
  for index in 0 ..< result:
    destination.storage.data[destination.start + index] = uint8(ord(source[index]))

proc stringGoSlice*(value: GoSlice[uint8]): string =
  result = newString(value.length)
  for index in 0 ..< value.length:
    result[index] = char(value.storage.data[value.start + index])

proc appendGoSlice*[T](value: GoSlice[T], items: varargs[T]): GoSlice[T] =
  if items.len > goTargetMaxSliceBytes - value.length:
    raise newException(ValueError, "Go byte slice append exceeds target maxSliceBytes")
  let newLength = value.length + items.len
  if newLength <= value.capacity:
    result = value
    result.length = newLength
  else:
    var newCapacity = max(value.capacity, 1)
    while newCapacity < newLength:
      if newCapacity > goTargetMaxSliceBytes div 2:
        newCapacity = goTargetMaxSliceBytes
      else:
        newCapacity *= 2
    result = makeGoSlice[T](newLength, newCapacity)
    for index in 0 ..< value.length:
      result.storage.data[index] = value.storage.data[value.start + index]
  for index in 0 ..< items.len:
    result.storage.data[result.start + value.length + index] = items[index]

proc appendGoSliceSpread*[T](value, source: GoSlice[T]): GoSlice[T] =
  if source.length > goTargetMaxSliceBytes - value.length:
    raise newException(ValueError, "Go byte slice append exceeds target maxSliceBytes")
  let newLength = value.length + source.length
  if newLength <= value.capacity:
    result = value
    result.length = newLength
    let destinationStart = result.start + value.length
    if result.storage == source.storage and
        destinationStart > source.start and
        destinationStart < source.start + source.length:
      var index = source.length
      while index > 0:
        dec index
        result.storage.data[destinationStart + index] =
          source.storage.data[source.start + index]
    else:
      for index in 0 ..< source.length:
        result.storage.data[destinationStart + index] =
          source.storage.data[source.start + index]
  else:
    var newCapacity = max(value.capacity, 1)
    while newCapacity < newLength:
      if newCapacity > goTargetMaxSliceBytes div 2:
        newCapacity = goTargetMaxSliceBytes
      else:
        newCapacity *= 2
    result = makeGoSlice[T](newLength, newCapacity)
    for index in 0 ..< value.length:
      result.storage.data[index] = value.storage.data[value.start + index]
    for index in 0 ..< source.length:
      result.storage.data[value.length + index] =
        source.storage.data[source.start + index]

proc appendGoStringSpread*(value: GoSlice[uint8], source: string): GoSlice[uint8] =
  if source.len > goTargetMaxSliceBytes - value.length:
    raise newException(ValueError, "Go byte slice append exceeds target maxSliceBytes")
  let newLength = value.length + source.len
  if newLength <= value.capacity:
    result = value
    result.length = newLength
  else:
    var newCapacity = max(value.capacity, 1)
    while newCapacity < newLength:
      if newCapacity > goTargetMaxSliceBytes div 2:
        newCapacity = goTargetMaxSliceBytes
      else:
        newCapacity *= 2
    result = makeGoSlice[uint8](newLength, newCapacity)
    for index in 0 ..< value.length:
      result.storage.data[index] = value.storage.data[value.start + index]
  for index in 0 ..< source.len:
    result.storage.data[result.start + value.length + index] = uint8(ord(source[index]))

proc copyGoSliceToArray*[N: static[int], T](value: GoSlice[T]): array[N, T] =
  if value.length < N:
    raise newException(IndexDefect, "Go slice-to-array conversion requires sufficient length")
  for index in 0 ..< N:
    result[index] = value[index]

proc viewGoSliceAsArray*[N: static[int], T](value: GoSlice[T]): GoArrayView[N, T] =
  if value.length < N:
    raise newException(IndexDefect, "Go slice-to-array pointer conversion requires sufficient length")
  result.storage = value.storage
  result.start = value.start

proc isNilGoArrayView*[N: static[int], T](value: GoArrayView[N, T]): bool =
  value.storage == nil

proc `[]`*[N: static[int], T; I: SomeInteger](value: GoArrayView[N, T]; index: I): T =
  let offset = int(index)
  if offset < 0 or offset >= N:
    raise newException(IndexDefect, "Go pointer-to-array index out of range")
  return value.storage.data[value.start + offset]

proc `[]=`*[N: static[int], T; I: SomeInteger](value: GoArrayView[N, T]; index: I; item: T) =
  let offset = int(index)
  if offset < 0 or offset >= N:
    raise newException(IndexDefect, "Go pointer-to-array index out of range")
  value.storage.data[value.start + offset] = item

proc `[]`*[T; I: SomeInteger](value: GoSlice[T]; index: I): T =
  let offset = int(index)
  if offset < 0 or offset >= value.length:
    raise newException(IndexDefect, "Go slice index out of range")
  return value.storage.data[value.start + offset]

proc `[]=`*[T; I: SomeInteger](value: GoSlice[T]; index: I; item: T) =
  let offset = int(index)
  if offset < 0 or offset >= value.length:
    raise newException(IndexDefect, "Go slice index out of range")
  value.storage.data[value.start + offset] = item

proc sliceGo*[T; I: SomeInteger; J: SomeInteger](value: GoSlice[T]; low: I; high: J): GoSlice[T] =
  let first = int(low)
  let last = int(high)
  if first < 0 or last < first or last > value.capacity:
    raise newException(IndexDefect, "Go slice bounds out of range")
  result.storage = value.storage
  result.start = value.start + first
  result.length = last - first
  result.capacity = value.capacity - first

proc sliceGoAll*[T](value: GoSlice[T]): GoSlice[T] =
  return sliceGo(value, 0, value.length)

proc sliceGoHighDefault*[T; I: SomeInteger](value: GoSlice[T]; low: I): GoSlice[T] =
  return sliceGo(value, low, value.length)

proc sliceGoFull*[T; I: SomeInteger; J: SomeInteger; K: SomeInteger](
    value: GoSlice[T]; low: I; high: J; maximum: K): GoSlice[T] =
  let first = int(low)
  let last = int(high)
  let limit = int(maximum)
  if first < 0 or last < first or limit < last or limit > value.capacity:
    raise newException(IndexDefect, "Go full slice bounds out of range")
  result.storage = value.storage
  result.start = value.start + first
  result.length = last - first
  result.capacity = limit - first

proc cloneGoSlice*[T](value: GoSlice[T]): GoSlice[T] =
  if value.storage == nil:
    return
  result = makeGoSlice[T](value.length)
  for index in 0 ..< value.length:
    result[index] = value[index]

proc `=destroy`(handle: var OpaqueHandleObj) =
  if handle.value != nil and handle.release != nil:
    discard handle.release(handle.value)
    handle.value = nil

proc initOpaqueHandle*(value: pointer; release: ReleaseProc): OpaqueHandle =
  assert value != nil
  assert release != nil
  ensureGoTargetAllocationAllowed()
  new(result)
  result.value = value
  result.release = release

proc close*(handle: OpaqueHandle): bool =
  if handle == nil or handle.value == nil:
    return true
  if not handle.release(handle.value):
    return false
  handle.value = nil
  return true

proc isClosed*(handle: OpaqueHandle): bool =
  return handle == nil or handle.value == nil

proc initWeakArena*(id: uint32): WeakArena =
  assert id != 0'u32
  result.id = id

proc registerWeak*(arena: var WeakArena; value: pointer): WeakID =
  if value == nil:
    return
  ensureGoTargetAllocationAllowed()
  var slot: uint32
  when goTargetBoundedContainers:
    if arena.freeCount != 0:
      arena.freeCount -= 1
      slot = arena.free[arena.freeCount]
    else:
      if arena.slotCount >= goTargetMaxObjects:
        raise newException(ValueError, "weak arena exceeds target maxObjects")
      slot = uint32(arena.slotCount)
      arena.slotCount += 1
      arena.slots[int(slot)].generation = 1'u32
  else:
    if arena.free.len != 0:
      slot = arena.free.pop()
    else:
      slot = uint32(arena.slots.len)
      arena.slots.add WeakSlot(generation: 1'u32)
  if arena.slots[int(slot)].generation == 0'u32:
    arena.slots[int(slot)].generation = 1'u32
  arena.slots[int(slot)].value = value
  result = WeakID(
    arena: arena.id,
    slot: slot,
    generation: arena.slots[int(slot)].generation,
  )

proc unregisterWeak*(arena: var WeakArena; id: WeakID): bool =
  if id.arena != arena.id:
    return false
  when goTargetBoundedContainers:
    if id.slot >= uint32(arena.slotCount):
      return false
  else:
    if id.slot >= uint32(arena.slots.len):
      return false
  let slot = int(id.slot)
  if arena.slots[slot].generation != id.generation or
      arena.slots[slot].value == nil:
    return false
  arena.slots[slot].value = nil
  if arena.slots[slot].generation == high(uint32):
    # Retire the slot instead of allowing generation wraparound and ABA.
    arena.slots[slot].generation = 0'u32
  else:
    arena.slots[slot].generation = arena.slots[slot].generation + 1'u32
    when goTargetBoundedContainers:
      assert arena.freeCount < goTargetMaxObjects
      arena.free[arena.freeCount] = id.slot
      arena.freeCount += 1
    else:
      arena.free.add id.slot
  return true

proc resolveWeak*(arena: WeakArena; id: WeakID): pointer =
  if id.arena != arena.id:
    return nil
  when goTargetBoundedContainers:
    if id.slot >= uint32(arena.slotCount):
      return nil
  else:
    if id.slot >= uint32(arena.slots.len):
      return nil
  let slot = int(id.slot)
  if arena.slots[slot].generation != id.generation:
    return nil
  return arena.slots[slot].value
