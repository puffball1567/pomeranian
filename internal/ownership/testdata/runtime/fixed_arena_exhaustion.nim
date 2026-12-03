proc exhaustFixedArena() =
  var first = makeGoSlice[uint8](1)
  var second = makeGoSlice[uint8](1)
  var third = makeGoSlice[uint8](1)
  first[0] = 1'u8
  second[0] = 2'u8
  third[0] = 3'u8

exhaustFixedArena()
