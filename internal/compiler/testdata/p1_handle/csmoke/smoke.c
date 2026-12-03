#include <stdint.h>
#include <stdio.h>
#include "generated.h"

int main(void) {
  uint64_t handle = 0;
  int32_t first = 0;
  int32_t second = 0;
  if (!gtn_new_counter(3, &handle) || handle == 0) {
    return 1;
  }
  if (!gtn_counter_add(handle, 4, &first) || first != 7) {
    return 2;
  }
  if (!gtn_counter_reset(handle)) {
    return 3;
  }
  if (!gtn_counter_add(handle, 5, &second) || second != 5) {
    return 4;
  }
  if (!gtn_counter_release(handle)) {
    return 5;
  }
  if (gtn_counter_add(handle, 1, &second)) {
    return 6;
  }
  if (gtn_counter_release(handle)) {
    return 7;
  }
  printf("%d\n", first * 10 + second);
  return 0;
}
