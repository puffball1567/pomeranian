type ArenaHandleValue = object
  number: int32

proc arenaRelease(value: pointer): bool =
  return value != nil

proc runFixedArena() =
  let initial = goTargetArenaStats()
  assert initial.capacityBytes == 65536'u64
  assert initial.liveBytes == 0'u64
  assert initial.liveAllocations == 0'u64
  assert not initial.frozen

  block:
    var bytes = makeGoSlice[uint8](2, 8)
    bytes[0] = 3'u8
    bytes[1] = 4'u8
    var values = makeGoMap[int32, uint32]()
    values[1'i32] = 7'u32
    var handle = initOpaqueHandle(cast[pointer](addr bytes), arenaRelease)
    let live = goTargetArenaStats()
    assert live.liveBytes > 0'u64
    assert live.liveAllocations >= 3'u64
    assert bytes[0] + bytes[1] == 7'u8
    assert values[1'i32] == 7'u32
    assert handle.close()

  let released = goTargetArenaStats()
  assert released.liveBytes == 0'u64
  assert released.liveAllocations == 0'u64
  assert released.highWaterBytes > 0'u64
  assert released.highWaterBytes < released.capacityBytes
  assert released.highWaterAllocations >= 3'u64
  assert released.highWaterAllocations <= uint64(goTargetMaxObjects)

  freezeGoTargetAllocations()
  assert goTargetAllocationsAreFrozen() == false
  assert goTargetArenaStats().frozen
  block:
    var afterFreeze = makeGoSlice[uint8](1)
    afterFreeze[0] = 9'u8
    assert afterFreeze[0] == 9'u8
  assert goTargetArenaStats().liveAllocations == 0'u64

runFixedArena()
