#pragma once
// @koichiro
#include <bit>
#include <cstdint>
#include <memory>
#include <utility>
namespace free_ref_results {
enum class Mode:std::uint8_t{zero,one,two,three};
inline std::uint64_t live=0,created=0,released=0,stable_word=0;
inline void reset() noexcept{live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
struct Payload {
 bool boolean;std::int8_t i8;std::uint8_t u8;std::int16_t i16;std::uint16_t u16;
 std::int32_t i32;std::uint32_t u32;std::int64_t i64;std::uint64_t u64;float f32;double f64;Mode mode;
 explicit Payload(std::uint64_t n) noexcept:boolean(n!=0),i8(std::bit_cast<std::int8_t>(static_cast<std::uint8_t>(n))),u8(static_cast<std::uint8_t>(n)),i16(std::bit_cast<std::int16_t>(static_cast<std::uint16_t>(n))),u16(static_cast<std::uint16_t>(n)),i32(std::bit_cast<std::int32_t>(static_cast<std::uint32_t>(n))),u32(static_cast<std::uint32_t>(n)),i64(std::bit_cast<std::int64_t>(n)),u64(n),f32(static_cast<float>(n%65536)*0.25f),f64(static_cast<double>(n%1048576)*0.125),mode(static_cast<Mode>(n%4)){}
};
// @raii
class Number {
 std::unique_ptr<Payload> value;
public:
 explicit Number(std::uint64_t n) noexcept:value(std::make_unique<Payload>(n)){++live;++created;}
 Number(const Number&)=delete;Number& operator=(const Number&)=delete;
 Number(Number&& n) noexcept:value(std::move(n.value)){}
 Number& operator=(Number&& n) noexcept{if(this!=&n){if(value){--live;++released;}value=std::move(n.value);}return *this;}
 ~Number() noexcept{if(value){--live;++released;}}
 Payload& data() & noexcept{return *value;}
 const Payload& data() const & noexcept{return *value;}
};
using Alias=Number;
// @borrows(value)
inline const bool& read_boolean(const Number& value) noexcept{return value.data().boolean;}
// @borrows(value)
inline bool& ref_boolean(Number& value) noexcept{return value.data().boolean;}
// @borrows(value)
inline bool&& take_boolean(Number&& value) noexcept{return std::move(value.data().boolean);}
// @borrows(value)
inline const bool&& inspect_boolean(const Number&& value) noexcept{return std::move(value.data().boolean);}
// @borrows(value)
inline const std::int8_t& read_i8(const Number& value) noexcept{return value.data().i8;}
// @borrows(value)
inline std::int8_t& ref_i8(Number& value) noexcept{return value.data().i8;}
// @borrows(value)
inline std::int8_t&& take_i8(Number&& value) noexcept{return std::move(value.data().i8);}
// @borrows(value)
inline const std::int8_t&& inspect_i8(const Number&& value) noexcept{return std::move(value.data().i8);}
// @borrows(value)
inline const std::uint8_t& read_u8(const Number& value) noexcept{return value.data().u8;}
// @borrows(value)
inline std::uint8_t& ref_u8(Number& value) noexcept{return value.data().u8;}
// @borrows(value)
inline std::uint8_t&& take_u8(Number&& value) noexcept{return std::move(value.data().u8);}
// @borrows(value)
inline const std::uint8_t&& inspect_u8(const Number&& value) noexcept{return std::move(value.data().u8);}
// @borrows(value)
inline const std::int16_t& read_i16(const Number& value) noexcept{return value.data().i16;}
// @borrows(value)
inline std::int16_t& ref_i16(Number& value) noexcept{return value.data().i16;}
// @borrows(value)
inline std::int16_t&& take_i16(Number&& value) noexcept{return std::move(value.data().i16);}
// @borrows(value)
inline const std::int16_t&& inspect_i16(const Number&& value) noexcept{return std::move(value.data().i16);}
// @borrows(value)
inline const std::uint16_t& read_u16(const Number& value) noexcept{return value.data().u16;}
// @borrows(value)
inline std::uint16_t& ref_u16(Number& value) noexcept{return value.data().u16;}
// @borrows(value)
inline std::uint16_t&& take_u16(Number&& value) noexcept{return std::move(value.data().u16);}
// @borrows(value)
inline const std::uint16_t&& inspect_u16(const Number&& value) noexcept{return std::move(value.data().u16);}
// @borrows(value)
inline const std::int32_t& read_i32(const Number& value) noexcept{return value.data().i32;}
// @borrows(value)
inline std::int32_t& ref_i32(Number& value) noexcept{return value.data().i32;}
// @borrows(value)
inline std::int32_t&& take_i32(Number&& value) noexcept{return std::move(value.data().i32);}
// @borrows(value)
inline const std::int32_t&& inspect_i32(const Number&& value) noexcept{return std::move(value.data().i32);}
// @borrows(value)
inline const std::uint32_t& read_u32(const Number& value) noexcept{return value.data().u32;}
// @borrows(value)
inline std::uint32_t& ref_u32(Number& value) noexcept{return value.data().u32;}
// @borrows(value)
inline std::uint32_t&& take_u32(Number&& value) noexcept{return std::move(value.data().u32);}
// @borrows(value)
inline const std::uint32_t&& inspect_u32(const Number&& value) noexcept{return std::move(value.data().u32);}
// @borrows(value)
inline const std::int64_t& read_i64(const Number& value) noexcept{return value.data().i64;}
// @borrows(value)
inline std::int64_t& ref_i64(Number& value) noexcept{return value.data().i64;}
// @borrows(value)
inline std::int64_t&& take_i64(Number&& value) noexcept{return std::move(value.data().i64);}
// @borrows(value)
inline const std::int64_t&& inspect_i64(const Number&& value) noexcept{return std::move(value.data().i64);}
// @borrows(value)
inline const std::uint64_t& read_u64(const Number& value) noexcept{return value.data().u64;}
// @borrows(value)
inline std::uint64_t& ref_u64(Number& value) noexcept{return value.data().u64;}
// @borrows(value)
inline std::uint64_t&& take_u64(Number&& value) noexcept{return std::move(value.data().u64);}
// @borrows(value)
inline const std::uint64_t&& inspect_u64(const Number&& value) noexcept{return std::move(value.data().u64);}
// @borrows(value)
inline const float& read_f32(const Number& value) noexcept{return value.data().f32;}
// @borrows(value)
inline float& ref_f32(Number& value) noexcept{return value.data().f32;}
// @borrows(value)
inline float&& take_f32(Number&& value) noexcept{return std::move(value.data().f32);}
// @borrows(value)
inline const float&& inspect_f32(const Number&& value) noexcept{return std::move(value.data().f32);}
// @borrows(value)
inline const double& read_f64(const Number& value) noexcept{return value.data().f64;}
// @borrows(value)
inline double& ref_f64(Number& value) noexcept{return value.data().f64;}
// @borrows(value)
inline double&& take_f64(Number&& value) noexcept{return std::move(value.data().f64);}
// @borrows(value)
inline const double&& inspect_f64(const Number&& value) noexcept{return std::move(value.data().f64);}
// @borrows(value)
inline const Mode& read_mode(const Number& value) noexcept{return value.data().mode;}
// @borrows(value)
inline Mode& ref_mode(Number& value) noexcept{return value.data().mode;}
// @borrows(value)
inline Mode&& take_mode(Number&& value) noexcept{return std::move(value.data().mode);}
// @borrows(value)
inline const Mode&& inspect_mode(const Number&& value) noexcept{return std::move(value.data().mode);}
// @borrows(value)
inline std::uint64_t& bump(Number& value,std::uint64_t n) noexcept{value.data().u64+=n;return value.data().u64;}
// @moves(value)
inline const std::uint64_t& stable(Number value) noexcept{stable_word=value.data().u64;return stable_word;}
// @borrows(a)
// @borrows(b)
inline const std::uint64_t& choose(const Number& a,const Number& b,bool first) noexcept{return first?a.data().u64:b.data().u64;}
// @borrows(a)
// @borrows(b)
inline std::uint64_t& choose(Number& a,Number& b,bool first) noexcept{return first?a.data().u64:b.data().u64;}
// @borrows(a)
// @borrows(b)
inline std::uint64_t&& pick(Number&& a,Number&& b,bool first) noexcept{return std::move(first?a.data().u64:b.data().u64);}
inline const std::uint64_t& bare() noexcept{return stable_word;}
class Operations {
public:
 using Word=const std::uint64_t&;
 // @borrows(value)
 static Word read(const Number& value) noexcept{return value.data().u64;}
 // @borrows(value)
 static std::uint64_t&& take(Number&& value) noexcept{return std::move(value.data().u64);}
 static const std::uint64_t& throwing(const Number& value){return value.data().u64;}
 static const std::uint64_t& deleted(const Number&) noexcept=delete;
private:
 static const std::uint64_t& hidden(const Number& value) noexcept{return value.data().u64;}
};
}
// @koichiro
// @spatial
// @initcheck
