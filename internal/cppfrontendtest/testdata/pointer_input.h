#pragma once
#include <stdint.h>
#define KIR_POINTER_INPUT_DECL(T, suffix) \
 T c_input_read_##suffix(const T*); \
 const T* c_input_echo_##suffix(const T*); \
 uint64_t c_input_sum_##suffix(const T*); \
 void c_input_out_##suffix(T*, const T*);
KIR_POINTER_INPUT_DECL(int8_t, i8)
KIR_POINTER_INPUT_DECL(int16_t, i16)
KIR_POINTER_INPUT_DECL(int32_t, i32)
KIR_POINTER_INPUT_DECL(int64_t, i64)
KIR_POINTER_INPUT_DECL(uint8_t, u8)
KIR_POINTER_INPUT_DECL(uint16_t, u16)
KIR_POINTER_INPUT_DECL(uint32_t, u32)
KIR_POINTER_INPUT_DECL(uint64_t, u64)
#undef KIR_POINTER_INPUT_DECL
uint64_t c_input_large(const uint8_t*);
uint64_t c_input_empty(const uint8_t*);
void c_input_reset(void);
uint64_t c_input_count(void);
