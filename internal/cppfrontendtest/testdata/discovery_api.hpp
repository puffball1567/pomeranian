// @koichiro
#pragma once
#include <cstdint>
namespace discovered {
using Signed = std::int64_t;
using Unsigned = std::uint64_t;
using Read = const Unsigned&;
inline std::int8_t i8(std::int8_t x) noexcept { return x; }
inline std::int16_t i16(std::int16_t x) noexcept { return x; }
inline std::int32_t i32(std::int32_t x) noexcept { return x; }
inline std::int64_t i64(std::int64_t x) noexcept { return x; }
inline std::uint8_t u8(std::uint8_t x) noexcept { return x; }
inline std::uint16_t u16(std::uint16_t x) noexcept { return x; }
inline std::uint32_t u32(std::uint32_t x) noexcept { return x; }
inline std::uint64_t u64(std::uint64_t x) noexcept { return x; }
inline bool boolean(bool x) noexcept { return x; }
inline float f32(float x) noexcept { return x; }
inline double f64(double x) noexcept { return x; }
inline Unsigned mix(Unsigned x, Read y) noexcept { return (x ^ y) + Unsigned{17}; }
Signed choose(Signed) noexcept;
inline std::int64_t choose(std::int64_t x) noexcept { return x; }
inline bool choose(bool x) noexcept { return !x; }
inline void touch() noexcept {}
int* unsupported_pointer(int*) noexcept;
}
// @spatial
// @initcheck
// @koichiro
