#ifndef KIR_OUT_RESULT_H
#define KIR_OUT_RESULT_H
#include <stdint.h>
#include <stddef.h>
#define KIR_OUT_DECL(T, suffix) \
  void c_out_##suffix(T value, T* output); \
  void c_buffer_##suffix(T value, T* output, size_t count);
KIR_OUT_DECL(int8_t, i8)
KIR_OUT_DECL(int16_t, i16)
KIR_OUT_DECL(int32_t, i32)
KIR_OUT_DECL(int64_t, i64)
KIR_OUT_DECL(uint8_t, u8)
KIR_OUT_DECL(uint16_t, u16)
KIR_OUT_DECL(uint32_t, u32)
KIR_OUT_DECL(uint64_t, u64)
#undef KIR_OUT_DECL
void c_out_zero(uint64_t* output);
void c_out_next(uint64_t* output);
void c_out_partial(uint64_t value, uint64_t* output, size_t count);
void c_out_mix(const uint8_t* input, size_t count, uint8_t* output, size_t capacity);
void c_out_reset(void);
uint64_t c_out_calls(void);
#endif
