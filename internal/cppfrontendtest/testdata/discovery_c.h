// @koichiro
#pragma once
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
inline uint32_t discovery_double(uint32_t x) { return x + x; }
}
#else
uint32_t discovery_double(uint32_t x);
#endif
// @spatial
// @initcheck
// @koichiro
