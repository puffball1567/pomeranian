#pragma once
// @koichiro
#include <bit>
#include <cstdint>
#include <memory>
#include <utility>
namespace native_ref_results {
enum class Mode:std::uint8_t{zero,one,two,three};
inline std::uint64_t live=0,created=0,released=0;
inline void reset() noexcept{live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
struct Payload{
 bool boolean;std::int8_t i8;std::uint8_t u8;std::int16_t i16;std::uint16_t u16;
 std::int32_t i32;std::uint32_t u32;std::int64_t i64;std::uint64_t u64;float f32;double f64;Mode mode;
 explicit Payload(std::uint64_t n) noexcept:boolean(n!=0),i8(std::bit_cast<std::int8_t>(static_cast<std::uint8_t>(n))),u8(static_cast<std::uint8_t>(n)),i16(std::bit_cast<std::int16_t>(static_cast<std::uint16_t>(n))),u16(static_cast<std::uint16_t>(n)),i32(std::bit_cast<std::int32_t>(static_cast<std::uint32_t>(n))),u32(static_cast<std::uint32_t>(n)),i64(std::bit_cast<std::int64_t>(n)),u64(n),f32(static_cast<float>(n%65536)*0.25f),f64(static_cast<double>(n%1048576)*0.125),mode(static_cast<Mode>(n%4)){}
};
// @raii
class Number{
 std::unique_ptr<Payload> value;
public:
 explicit Number(std::uint64_t n) noexcept:value(std::make_unique<Payload>(n)){++live;++created;}
 Number(const Number&)=delete;Number& operator=(const Number&)=delete;
 Number(Number&& other) noexcept:value(std::move(other.value)){}
 Number& operator=(Number&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);}return *this;}
 ~Number() noexcept{if(value){--live;++released;}}
 const bool& read_bool() const & noexcept{return value->boolean;}
 const std::int8_t& read_i8() const & noexcept{return value->i8;}
 const std::uint8_t& read_u8() const & noexcept{return value->u8;}
 const std::int16_t& read_i16() const & noexcept{return value->i16;}
 const std::uint16_t& read_u16() const & noexcept{return value->u16;}
 const std::int32_t& read_i32() const & noexcept{return value->i32;}
 const std::uint32_t& read_u32() const & noexcept{return value->u32;}
 const std::int64_t& read_i64() const & noexcept{return value->i64;}
 const std::uint64_t& read_u64() const & noexcept{return value->u64;}
 const float& read_f32() const & noexcept{return value->f32;}
 const double& read_f64() const & noexcept{return value->f64;}
 const Mode& read_mode() const & noexcept{return value->mode;}
 std::uint64_t& bump() & noexcept{value->u64+=7;return value->u64;}
 Number& operator+=(std::uint64_t n) & noexcept{value->u64+=n;return *this;}
 const Number& inspect() const & noexcept{return *this;}
 const std::uint64_t& finish() const && noexcept{return value->u64;}
 std::uint64_t& finish_mut() && noexcept{value->u64+=11;return value->u64;}
 Number& touch() && noexcept{value->u64+=13;return *this;}
 const Number& inspect_r() const && noexcept{return *this;}
 bool&& take_bool() && noexcept{return std::move(value->boolean);}
 const bool&& take_bool() const && noexcept{return std::move(std::as_const(value->boolean));}
 std::int8_t&& take_i8() && noexcept{return std::move(value->i8);}
 const std::int8_t&& take_i8() const && noexcept{return std::move(std::as_const(value->i8));}
 std::uint8_t&& take_u8() && noexcept{return std::move(value->u8);}
 const std::uint8_t&& take_u8() const && noexcept{return std::move(std::as_const(value->u8));}
 std::int16_t&& take_i16() && noexcept{return std::move(value->i16);}
 const std::int16_t&& take_i16() const && noexcept{return std::move(std::as_const(value->i16));}
 std::uint16_t&& take_u16() && noexcept{return std::move(value->u16);}
 const std::uint16_t&& take_u16() const && noexcept{return std::move(std::as_const(value->u16));}
 std::int32_t&& take_i32() && noexcept{return std::move(value->i32);}
 const std::int32_t&& take_i32() const && noexcept{return std::move(std::as_const(value->i32));}
 std::uint32_t&& take_u32() && noexcept{return std::move(value->u32);}
 const std::uint32_t&& take_u32() const && noexcept{return std::move(std::as_const(value->u32));}
 std::int64_t&& take_i64() && noexcept{return std::move(value->i64);}
 const std::int64_t&& take_i64() const && noexcept{return std::move(std::as_const(value->i64));}
 std::uint64_t&& take_u64() && noexcept{return std::move(value->u64);}
 const std::uint64_t&& take_u64() const && noexcept{return std::move(std::as_const(value->u64));}
 float&& take_f32() && noexcept{return std::move(value->f32);}
 const float&& take_f32() const && noexcept{return std::move(std::as_const(value->f32));}
 double&& take_f64() && noexcept{return std::move(value->f64);}
 const double&& take_f64() const && noexcept{return std::move(std::as_const(value->f64));}
 Mode&& take_mode() && noexcept{return std::move(value->mode);}
 const Mode&& take_mode() const && noexcept{return std::move(std::as_const(value->mode));}
 const std::uint64_t&& peek_rvalue() const & noexcept{return std::move(std::as_const(value->u64));}
 std::uint64_t&& bump_rvalue() & noexcept{value->u64+=7;return std::move(value->u64);}
 Number&& finish_self() && noexcept{return std::move(*this);}
 const Number&& finish_self() const && noexcept{return std::move(*this);}
 Number&& view_self() & noexcept{return std::move(*this);}
 const Number&& view_self() const & noexcept{return std::move(*this);}
 using WordRvalue=const std::uint64_t&&;
 WordRvalue alias_rvalue() const & noexcept{return std::move(std::as_const(value->u64));}
 volatile std::uint64_t&& volatile_rvalue() && noexcept{return static_cast<volatile std::uint64_t&&>(value->u64);}
 const std::uint64_t& throwing() const & {return value->u64;}
 const std::uint64_t& deleted() const & noexcept=delete;
 std::uint64_t scalar() const & noexcept{return value->u64;}
 const Number& other_kind() const & noexcept{return *this;}
private:
 const std::uint64_t& hidden() const & noexcept{return value->u64;}
};
using Alias=Number;
}
// @koichiro
// @spatial
// @initcheck
