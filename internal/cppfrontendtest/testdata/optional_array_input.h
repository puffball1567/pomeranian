#pragma once
#include <stdint.h>
#include <stddef.h>
#define KIR_OPTIONAL_ARRAY_DECL(T, suffix) \
 uint64_t c_option_sum_##suffix(const T*); \
 uint64_t c_option_counted_##suffix(const T*, size_t); \
 const T* c_option_echo_##suffix(const T*);
KIR_OPTIONAL_ARRAY_DECL(int8_t, i8)
KIR_OPTIONAL_ARRAY_DECL(int16_t, i16)
KIR_OPTIONAL_ARRAY_DECL(int32_t, i32)
KIR_OPTIONAL_ARRAY_DECL(int64_t, i64)
KIR_OPTIONAL_ARRAY_DECL(uint8_t, u8)
KIR_OPTIONAL_ARRAY_DECL(uint16_t, u16)
KIR_OPTIONAL_ARRAY_DECL(uint32_t, u32)
KIR_OPTIONAL_ARRAY_DECL(uint64_t, u64)
#undef KIR_OPTIONAL_ARRAY_DECL
uint64_t c_option_empty(const uint8_t*);
uint8_t c_option_mark(uint8_t);
void c_option_reset(void);
uint64_t c_option_calls(void);
uint64_t c_option_trace(void);
