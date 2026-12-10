// @koichiro
#pragma once
#include <cstdint>
namespace enum_fixture {
enum class I8:std::int8_t{Zero=0,One=1,High=127};
enum class I16:std::int16_t{Zero=0,One=1,High=32767};
enum class I32:std::int32_t{Zero=0,One=1,High=2147483647};
enum class I64:std::int64_t{Zero=0,One=1,High=9223372036854775807LL};
enum class U8:std::uint8_t{Zero=0,One=1,High=255};
enum class U16:std::uint16_t{Zero=0,One=1,High=65535};
enum class U32:std::uint32_t{Zero=0,One=1,High=4294967295U};
enum class U64:std::uint64_t{Zero=0,One=1,High=18446744073709551615ULL};
enum class Other:std::uint8_t{One=1};
enum class Custom:std::uint8_t{One=1};
inline bool operator==(Custom,Custom) noexcept{return true;}
enum Plain{PlainZero,PlainOne};
inline I8 echo_i8(I8 x) noexcept{return x;}
inline I16 echo_i16(I16 x) noexcept{return x;}
inline I32 echo_i32(I32 x) noexcept{return x;}
inline I64 echo_i64(I64 x) noexcept{return x;}
inline U8 echo_u8(U8 x) noexcept{return x;}
inline U16 echo_u16(U16 x) noexcept{return x;}
inline U32 echo_u32(U32 x) noexcept{return x;}
inline U64 echo_u64(U64 x) noexcept{return x;}
inline I8 choose_i8(const I8&,const I8& y) noexcept{return y;}
inline I16 choose_i16(const I16&,const I16& y) noexcept{return y;}
inline I32 choose_i32(const I32&,const I32& y) noexcept{return y;}
inline I64 choose_i64(const I64&,const I64& y) noexcept{return y;}
inline U8 choose_u8(const U8&,const U8& y) noexcept{return y;}
inline U16 choose_u16(const U16&,const U16& y) noexcept{return y;}
inline U32 choose_u32(const U32&,const U32& y) noexcept{return y;}
inline U64 choose_u64(const U64&,const U64& y) noexcept{return y;}
inline std::uint64_t trace=0,calls=0;
inline void reset() noexcept{trace=0;calls=0;}
inline U8 step(std::uint8_t x) noexcept{trace=trace*10+x;++calls;return static_cast<U8>(x);}
inline std::uint64_t pair(U8 a,U8 b) noexcept{return (std::uint64_t(a)<<8)|std::uint64_t(b);}
inline std::uint64_t get_trace() noexcept{return trace;}
inline std::uint64_t get_calls() noexcept{return calls;}
}
// @spatial
// @initcheck
// @koichiro
