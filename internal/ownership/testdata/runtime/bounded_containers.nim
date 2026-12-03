import p1runtime

type HandleValue = object
  number: int32

proc releaseNoop(value: pointer): bool =
  return value != nil

proc runBoundedContainers() =
  assert goTargetMaxSliceBytes == 4
  assert goTargetMaxMapEntries == 2
  assert goTargetMaxObjects == 2
  assert not goTargetAllowAllocationAfterInit

  var bytes = makeGoSlice[uint8](2, 4)
  bytes[0] = 3'u8
  bytes[1] = 4'u8
  assert bytes[0] + bytes[1] == 7'u8
  var bytesAlias = bytes
  clearGoSlice(bytesAlias)
  assert bytes[0] == 0'u8 and bytes[1] == 0'u8
  assert lenGoSlice(bytes) == 2 and capGoSlice(bytes) == 4
  var nilBytes: GoSlice[uint8]
  clearGoSlice(nilBytes)
  assert isNilGoSlice(nilBytes)

  var caughtSlice = false
  try:
    discard makeGoSlice[uint8](5, 5)
  except ValueError:
    caughtSlice = true
  assert caughtSlice

  var values = makeGoMap[int32, uint32](2)
  values[1'i32] = 10'u32
  values[2'i32] = 20'u32
  values[2'i32] = 21'u32
  assert lenGoMap(values) == 2

  var caughtMap = false
  try:
    values[3'i32] = 30'u32
  except ValueError:
    caughtMap = true
  assert caughtMap

  deleteGoMap(values, 1'i32)
  values[3'i32] = 30'u32
  assert lenGoMap(values) == 2

  var caughtHint = false
  try:
    discard makeGoMap[int32, uint32](3)
  except ValueError:
    caughtHint = true
  assert caughtHint

  var weakArena = initWeakArena(1'u32)
  var firstMarker, secondMarker, thirdMarker: int32
  let firstWeak = registerWeak(weakArena, cast[pointer](addr firstMarker))
  let secondWeak = registerWeak(weakArena, cast[pointer](addr secondMarker))
  assert resolveWeak(weakArena, firstWeak) == cast[pointer](addr firstMarker)
  assert resolveWeak(weakArena, secondWeak) == cast[pointer](addr secondMarker)
  var caughtWeakCapacity = false
  try:
    discard registerWeak(weakArena, cast[pointer](addr thirdMarker))
  except ValueError:
    caughtWeakCapacity = true
  assert caughtWeakCapacity
  assert unregisterWeak(weakArena, firstWeak)
  let reusedWeak = registerWeak(weakArena, cast[pointer](addr thirdMarker))
  assert reusedWeak.slot == firstWeak.slot
  assert reusedWeak.generation != firstWeak.generation
  assert resolveWeak(weakArena, firstWeak) == nil
  assert unregisterWeak(weakArena, secondWeak)
  assert unregisterWeak(weakArena, reusedWeak)

  var exportArena = initExportHandleArena[HandleValue](1'u16)
  var firstValue, secondValue, thirdValue: ref HandleValue
  new(firstValue)
  new(secondValue)
  new(thirdValue)
  firstValue.number = 1
  secondValue.number = 2
  thirdValue.number = 3
  let firstHandle = registerExportHandle(exportArena, firstValue)
  let secondHandle = registerExportHandle(exportArena, secondValue)
  assert firstHandle != 0'u64 and secondHandle != 0'u64
  assert registerExportHandle(exportArena, thirdValue) == 0'u64
  assert releaseExportHandle(exportArena, firstHandle)
  let reusedHandle = registerExportHandle(exportArena, thirdValue)
  assert reusedHandle != 0'u64 and reusedHandle != firstHandle
  assert resolveExportHandle(exportArena, firstHandle) == nil
  assert releaseExportHandle(exportArena, secondHandle)
  assert releaseExportHandle(exportArena, reusedHandle)

  freezeGoTargetAllocations()
  assert goTargetAllocationsAreFrozen()
  var caughtFrozenSlice = false
  try:
    discard makeGoSlice[uint8](1)
  except ValueError:
    caughtFrozenSlice = true
  assert caughtFrozenSlice
  var caughtFrozenMap = false
  try:
    discard makeGoMap[int32, int32]()
  except ValueError:
    caughtFrozenMap = true
  assert caughtFrozenMap
  var caughtFrozenWeak = false
  try:
    discard registerWeak(weakArena, cast[pointer](addr firstMarker))
  except ValueError:
    caughtFrozenWeak = true
  assert caughtFrozenWeak
  assert registerExportHandle(exportArena, firstValue) == 0'u64
  var caughtFrozenHandle = false
  try:
    discard initOpaqueHandle(cast[pointer](addr firstMarker), releaseNoop)
  except ValueError:
    caughtFrozenHandle = true
  assert caughtFrozenHandle

runBoundedContainers()
echo 1
