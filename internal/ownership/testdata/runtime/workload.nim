import p1runtime

type
  Document = ref DocumentObj
  Section = ref SectionObj

  DocumentObj = object
    weakID: WeakID
    section: Section

  SectionObj = object
    weakID: WeakID
    owner: WeakID

  HandleValue = object
    number: int32

var
  documentArena = initWeakArena(1'u32)
  sectionArena = initWeakArena(2'u32)
  documentDestroys: int32
  sectionDestroys: int32
  releaseAttempts: int32
  releases: int32
  handleDestroys: int32

proc `=destroy`(value: var HandleValue) =
  handleDestroys += 1

proc flakyRelease(value: pointer): bool =
  assert value != nil
  releaseAttempts += 1
  if releaseAttempts == 1:
    return false
  releases += 1
  return true

proc successfulRelease(value: pointer): bool =
  assert value != nil
  releaseAttempts += 1
  releases += 1
  return true

proc `=destroy`(value: var SectionObj) =
  if value.weakID.generation != 0'u32 and
      unregisterWeak(sectionArena, value.weakID):
    sectionDestroys += 1

proc `=destroy`(value: var DocumentObj) =
  if value.weakID.generation != 0'u32 and
      unregisterWeak(documentArena, value.weakID):
    documentDestroys += 1
  `=destroy`(value.section)

proc newDocument(): Document =
  new(result)
  result.weakID = registerWeak(documentArena, cast[pointer](result))

proc newSection(): Section =
  new(result)
  result.weakID = registerWeak(sectionArena, cast[pointer](result))

proc resolveDocument(id: WeakID): Document =
  let raw = resolveWeak(documentArena, id)
  if raw != nil:
    result = cast[Document](raw)

proc runWorkload() =
  var bytes = makeGoSlice[uint8](int(2'i32), int(4'i32))
  bytes[0] = 3'u8
  bytes[1] = 4'u8
  var sliceAlias = sliceGo(bytes, 1'i32, 2'i32)
  sliceAlias[0] = 5'u8
  assert bytes[1] == 5'u8
  assert lenGoSlice(sliceAlias) == 1
  assert capGoSlice(sliceAlias) == 3
  var extended = sliceGo(bytes, 2, 4)
  extended[0] = 6'u8
  assert extended[0] == 6'u8
  var copied = cloneGoSlice(bytes)
  copied[0] = 9'u8
  assert bytes[0] == 3'u8
  assert copied[0] == 9'u8
  var nilBytes: GoSlice[uint8]
  assert isNilGoSlice(nilBytes)
  let nilView = sliceGo(nilBytes, 0, 0)
  assert isNilGoSlice(nilView)
  var caughtIndex = false
  try:
    discard bytes[2]
  except IndexDefect:
    caughtIndex = true
  assert caughtIndex
  var caughtBounds = false
  try:
    discard sliceGo(bytes, 0, 5)
  except IndexDefect:
    caughtBounds = true
  assert caughtBounds
  var caughtMake = false
  try:
    discard makeGoSlice[uint8](-1, 0)
  except ValueError:
    caughtMake = true
  assert caughtMake

  var values = makeGoMap[int32, uint32]()
  let negativeHintValues = makeGoMap[int32, uint32](-1)
  assert not isNilGoMap(negativeHintValues) and lenGoMap(negativeHintValues) == 0
  values[1'i32] = 4'u32
  var valuesAlias = values
  valuesAlias[1'i32] = 6'u32
  assert values[1'i32] == 6'u32
  assert values[99'i32] == 0'u32
  assert lenGoMap(values) == 1
  let foundValue = lookupGoMap(values, 1'i32)
  assert foundValue.f0 == 6'u32 and foundValue.f1
  let missingValue = lookupGoMap(values, 99'i32)
  assert missingValue.f0 == 0'u32 and not missingValue.f1
  var valuesCopy = cloneGoMap(values)
  valuesCopy[1'i32] = 9'u32
  assert values[1'i32] == 6'u32
  assert valuesCopy[1'i32] == 9'u32
  clearGoMap(valuesCopy)
  assert lenGoMap(valuesCopy) == 0
  var nilValues: GoMap[int32, uint32]
  assert isNilGoMap(nilValues)
  assert nilValues[1'i32] == 0'u32
  deleteGoMap(nilValues, 1'i32)
  clearGoMap(nilValues)
  deleteGoMap(values, 1'i32)
  assert lenGoMap(values) == 0
  var caughtNilMap = false
  try:
    nilValues[1'i32] = 1'u32
  except ValueError:
    caughtNilMap = true
  assert caughtNilMap

  var exportArena = initExportHandleArena[HandleValue](17'u16)
  var otherExportArena = initExportHandleArena[HandleValue](18'u16)
  var handleValue: ref HandleValue
  new(handleValue)
  handleValue.number = 41
  let firstHandle = registerExportHandle(exportArena, handleValue)
  assert firstHandle != 0'u64
  handleValue = nil
  assert handleDestroys == 0
  var resolvedHandle = resolveExportHandle(exportArena, firstHandle)
  assert resolvedHandle != nil and resolvedHandle.number == 41
  assert resolveExportHandle(otherExportArena, firstHandle) == nil
  resolvedHandle = nil
  assert releaseExportHandle(exportArena, firstHandle)
  assert handleDestroys == 1
  assert resolveExportHandle(exportArena, firstHandle) == nil
  assert not releaseExportHandle(exportArena, firstHandle)
  new(handleValue)
  let secondHandle = registerExportHandle(exportArena, handleValue)
  assert secondHandle != firstHandle
  handleValue = nil
  assert releaseExportHandle(exportArena, secondHandle)
  assert handleDestroys == 2

  var document = newDocument()
  var section = newSection()
  document.section = section
  section.owner = document.weakID

  let staleDocument = document.weakID
  var resolved = resolveDocument(section.owner)
  assert resolved == document
  resolved = nil
  document = nil
  assert resolveDocument(staleDocument) == nil

  var reused = newDocument()
  assert reused.weakID.slot == staleDocument.slot
  assert reused.weakID.generation != staleDocument.generation
  assert resolveDocument(staleDocument) == nil
  resolved = resolveDocument(reused.weakID)
  assert resolved == reused
  resolved = nil
  reused = nil

  section = nil
  assert documentDestroys == 2
  assert sectionDestroys == 1

  var handle = initOpaqueHandle(cast[pointer](1), flakyRelease)
  var alias = handle
  assert not handle.close()
  assert not handle.isClosed()
  assert alias.close()
  assert handle.isClosed()
  assert handle.close()
  handle = nil
  alias = nil
  assert releaseAttempts == 2
  assert releases == 1

  var fallback = initOpaqueHandle(cast[pointer](2), successfulRelease)
  fallback = nil
  assert releaseAttempts == 3
  assert releases == 2
  echo "1"

runWorkload()
