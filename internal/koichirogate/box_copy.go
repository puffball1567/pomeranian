package koichirogate

// An opaque native producer has no allocation model without @copy. The
// static control leaves the declared copy unowned so Koichiro has to flag it.
const boxCopyControl = `
int* gateCopyOpaque(const int*) noexcept;
int gateMissingCopyOwner() {
  int original = 41;
  // @mem gate_box_copy { free: free, owner: gateCopy }
  int* gateCopy = gateCopyOpaque(&original); // @copy gate_box_copy
  return gateCopy ? original : 0;
}
`
