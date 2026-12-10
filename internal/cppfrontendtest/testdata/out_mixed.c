// @koichiro
#include "out_mixed.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
#define KIR_MIXED_IMPL(T, suffix) \
 void c_mixed_plain_##suffix(T input, int32_t mode, uint16_t* tail, size_t ntail, uint32_t* written, T* data, size_t ndata) { \
   if (mode == 0) { \
     for (size_t i = 0; i < ndata; ++i) data[i] = input; \
     for (size_t i = 0; i < ntail; ++i) tail[i] = 11; \
     *written = (uint32_t)ndata; \
   } \
   if (mode == 2) { \
     if (ndata != 0) data[ndata - 1] = input; \
     if (ntail != 0) tail[ntail - 1] = 13; \
     *written = ndata != 0 ? 1 : 0; \
   } \
 } \
 int32_t c_mixed_status_##suffix(T input, int32_t mode, uint16_t* tail, size_t ntail, uint32_t* written, T* data, size_t ndata) { \
   c_mixed_plain_##suffix(input, mode, tail, ntail, written, data, ndata); \
   return mode == 1 ? -17 : (mode == 2 ? 29 : 0); \
 }
KIR_MIXED_IMPL(int8_t, i8)
KIR_MIXED_IMPL(int16_t, i16)
KIR_MIXED_IMPL(int32_t, i32)
KIR_MIXED_IMPL(int64_t, i64)
KIR_MIXED_IMPL(uint8_t, u8)
KIR_MIXED_IMPL(uint16_t, u16)
KIR_MIXED_IMPL(uint32_t, u32)
KIR_MIXED_IMPL(uint64_t, u64)
#undef KIR_MIXED_IMPL
