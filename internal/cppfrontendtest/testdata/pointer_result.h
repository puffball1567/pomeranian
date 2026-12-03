#ifndef KIR_POINTER_RESULT_H
#define KIR_POINTER_RESULT_H
#include <stdint.h>
#include <stddef.h>
#define KIR_POINTER_DECL(T, suffix) \
 T* c_pointer_mut_##suffix(T); \
 const T* c_pointer_const_##suffix(T); \
 const T* c_pointer_borrow_##suffix(size_t, const T*);
KIR_POINTER_DECL(int8_t, i8)
KIR_POINTER_DECL(int16_t, i16)
KIR_POINTER_DECL(int32_t, i32)
KIR_POINTER_DECL(int64_t, i64)
KIR_POINTER_DECL(uint8_t, u8)
KIR_POINTER_DECL(uint16_t, u16)
KIR_POINTER_DECL(uint32_t, u32)
KIR_POINTER_DECL(uint64_t, u64)
#undef KIR_POINTER_DECL
uint8_t* c_pointer_null(void);
const uint8_t* c_pointer_const_null(void);
void c_pointer_reset(void);
uint64_t c_pointer_calls(void);
uint64_t c_pointer_after(void);
#endif
