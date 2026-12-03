#include "generated.h"

int main(void) {
  if (gtn_mix(-3, 7, 2.5) != 10.0) {
    return 1;
  }
  if (gtn_flip(0) != 1 || gtn_flip(1) != 0) {
    return 2;
  }
  gtn_record(42);
  if (gtn_read() != 42) {
    return 3;
  }
  if (gtn_fold_widths(1, 2, 3, 4, 5, 6, 7, 8, 9.0f, 10.0) != 55) {
    return 4;
  }
  return 0;
}
