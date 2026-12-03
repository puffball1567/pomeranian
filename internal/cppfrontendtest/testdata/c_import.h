#ifndef KIR_C_IMPORT_H
#define KIR_C_IMPORT_H
#include <stddef.h>
#include <stdint.h>

/* An ordinary C header, with no C++ declarations or exception specifiers. */
void c_reset(void);
uint64_t c_calls(void);
uint64_t c_mix(uint64_t a, uint64_t b);
uint64_t c_bytes(const uint8_t* values, size_t count);
uint64_t c_text(const char* values, size_t count);
uint64_t c_string(const char* values);
#endif
