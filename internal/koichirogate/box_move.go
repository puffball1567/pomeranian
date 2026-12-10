package koichirogate

// An opaque native call is the direct test of Koichiro's line-level @move
// directive. The separate RAII control checks C++ move tracking.
const boxMoveControl = `
void gateMoveOpaque(void*) noexcept;
void gateDoubleExplicitMove() {
  // @mem gate_box_move { free: free, owner: gateMovedPointer }
  int* gateMovedPointer = (int*)malloc(sizeof(int));
  gateMoveOpaque(gateMovedPointer); // @move
  gateMoveOpaque(gateMovedPointer); // @move
}
`
