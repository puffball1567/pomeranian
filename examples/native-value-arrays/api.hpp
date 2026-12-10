#pragma once
// @koichiro
#include <array>
#include <bit>
#include <cstdint>
#include <memory>
#include <utility>
namespace native_arrays {
enum class volatile_mode:std::uint8_t{zero,one,two,three};
using Words=std::array<std::uint64_t,3>;
using Nested=std::array<std::array<std::uint64_t,2>,2>;
using Empty=std::array<std::uint64_t,0>;
inline std::uint64_t live=0,created=0,released=0;
inline void reset() noexcept{live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
struct Payload {
 std::array<bool,3> b;
 std::array<std::int8_t,3> i8;
 std::array<std::uint8_t,3> u8;
 std::array<std::int16_t,3> i16;
 std::array<std::uint16_t,3> u16;
 std::array<std::int32_t,3> i32;
 std::array<std::uint32_t,3> u32;
 std::array<std::int64_t,3> i64;
 std::array<std::uint64_t,3> u64;
 std::array<float,3> f32;
 std::array<double,3> f64;
 std::array<volatile_mode,3> mode;
 Nested nested;Empty empty;
 explicit Payload(std::uint64_t n) noexcept:b{(n+UINT64_C(0))!=0,(n+UINT64_C(1))!=0,(n+UINT64_C(2))!=0},i8{std::bit_cast<std::int8_t>(static_cast<std::uint8_t>((n+UINT64_C(0)))),std::bit_cast<std::int8_t>(static_cast<std::uint8_t>((n+UINT64_C(1)))),std::bit_cast<std::int8_t>(static_cast<std::uint8_t>((n+UINT64_C(2))))},u8{static_cast<std::uint8_t>((n+UINT64_C(0))),static_cast<std::uint8_t>((n+UINT64_C(1))),static_cast<std::uint8_t>((n+UINT64_C(2)))},i16{std::bit_cast<std::int16_t>(static_cast<std::uint16_t>((n+UINT64_C(0)))),std::bit_cast<std::int16_t>(static_cast<std::uint16_t>((n+UINT64_C(1)))),std::bit_cast<std::int16_t>(static_cast<std::uint16_t>((n+UINT64_C(2))))},u16{static_cast<std::uint16_t>((n+UINT64_C(0))),static_cast<std::uint16_t>((n+UINT64_C(1))),static_cast<std::uint16_t>((n+UINT64_C(2)))},i32{std::bit_cast<std::int32_t>(static_cast<std::uint32_t>((n+UINT64_C(0)))),std::bit_cast<std::int32_t>(static_cast<std::uint32_t>((n+UINT64_C(1)))),std::bit_cast<std::int32_t>(static_cast<std::uint32_t>((n+UINT64_C(2))))},u32{static_cast<std::uint32_t>((n+UINT64_C(0))),static_cast<std::uint32_t>((n+UINT64_C(1))),static_cast<std::uint32_t>((n+UINT64_C(2)))},i64{std::bit_cast<std::int64_t>(static_cast<std::uint64_t>((n+UINT64_C(0)))),std::bit_cast<std::int64_t>(static_cast<std::uint64_t>((n+UINT64_C(1)))),std::bit_cast<std::int64_t>(static_cast<std::uint64_t>((n+UINT64_C(2))))},u64{static_cast<std::uint64_t>((n+UINT64_C(0))),static_cast<std::uint64_t>((n+UINT64_C(1))),static_cast<std::uint64_t>((n+UINT64_C(2)))},f32{static_cast<float>((n+UINT64_C(0))%65536)*0.25f,static_cast<float>((n+UINT64_C(1))%65536)*0.25f,static_cast<float>((n+UINT64_C(2))%65536)*0.25f},f64{static_cast<double>((n+UINT64_C(0))%1048576)*0.125,static_cast<double>((n+UINT64_C(1))%1048576)*0.125,static_cast<double>((n+UINT64_C(2))%1048576)*0.125},mode{static_cast<volatile_mode>((n+UINT64_C(0))%4),static_cast<volatile_mode>((n+UINT64_C(1))%4),static_cast<volatile_mode>((n+UINT64_C(2))%4)},nested{{{n,n+1},{n+2,n+3}}},empty{}{}
};
// @raii
class Grid {
 std::unique_ptr<Payload> value;
public:
 explicit Grid(std::uint64_t n) noexcept:value(std::make_unique<Payload>(n)){++live;++created;}
 explicit Grid(const Words& input) noexcept:Grid(input[0]){value->u64=input;}
 Grid(const Grid&)=delete;Grid& operator=(const Grid&)=delete;
 Grid(Grid&& n) noexcept:value(std::move(n.value)){}
 Grid& operator=(Grid&& n) noexcept{if(this!=&n){if(value){--live;++released;}value=std::move(n.value);}return *this;}
 ~Grid() noexcept{if(value){--live;++released;}}
 std::array<bool,3> copy_b() const & noexcept{return value->b;}
 const std::array<bool,3>& read_b() const & noexcept{return value->b;}
 std::array<bool,3>& ref_b() & noexcept{return value->b;}
 std::array<bool,3>&& take_b() && noexcept{return std::move(value->b);}
 const std::array<bool,3>&& inspect_b() const && noexcept{return std::move(std::as_const(value->b));}
 std::array<std::int8_t,3> copy_i8() const & noexcept{return value->i8;}
 const std::array<std::int8_t,3>& read_i8() const & noexcept{return value->i8;}
 std::array<std::int8_t,3>& ref_i8() & noexcept{return value->i8;}
 std::array<std::int8_t,3>&& take_i8() && noexcept{return std::move(value->i8);}
 const std::array<std::int8_t,3>&& inspect_i8() const && noexcept{return std::move(std::as_const(value->i8));}
 std::array<std::uint8_t,3> copy_u8() const & noexcept{return value->u8;}
 const std::array<std::uint8_t,3>& read_u8() const & noexcept{return value->u8;}
 std::array<std::uint8_t,3>& ref_u8() & noexcept{return value->u8;}
 std::array<std::uint8_t,3>&& take_u8() && noexcept{return std::move(value->u8);}
 const std::array<std::uint8_t,3>&& inspect_u8() const && noexcept{return std::move(std::as_const(value->u8));}
 std::array<std::int16_t,3> copy_i16() const & noexcept{return value->i16;}
 const std::array<std::int16_t,3>& read_i16() const & noexcept{return value->i16;}
 std::array<std::int16_t,3>& ref_i16() & noexcept{return value->i16;}
 std::array<std::int16_t,3>&& take_i16() && noexcept{return std::move(value->i16);}
 const std::array<std::int16_t,3>&& inspect_i16() const && noexcept{return std::move(std::as_const(value->i16));}
 std::array<std::uint16_t,3> copy_u16() const & noexcept{return value->u16;}
 const std::array<std::uint16_t,3>& read_u16() const & noexcept{return value->u16;}
 std::array<std::uint16_t,3>& ref_u16() & noexcept{return value->u16;}
 std::array<std::uint16_t,3>&& take_u16() && noexcept{return std::move(value->u16);}
 const std::array<std::uint16_t,3>&& inspect_u16() const && noexcept{return std::move(std::as_const(value->u16));}
 std::array<std::int32_t,3> copy_i32() const & noexcept{return value->i32;}
 const std::array<std::int32_t,3>& read_i32() const & noexcept{return value->i32;}
 std::array<std::int32_t,3>& ref_i32() & noexcept{return value->i32;}
 std::array<std::int32_t,3>&& take_i32() && noexcept{return std::move(value->i32);}
 const std::array<std::int32_t,3>&& inspect_i32() const && noexcept{return std::move(std::as_const(value->i32));}
 std::array<std::uint32_t,3> copy_u32() const & noexcept{return value->u32;}
 const std::array<std::uint32_t,3>& read_u32() const & noexcept{return value->u32;}
 std::array<std::uint32_t,3>& ref_u32() & noexcept{return value->u32;}
 std::array<std::uint32_t,3>&& take_u32() && noexcept{return std::move(value->u32);}
 const std::array<std::uint32_t,3>&& inspect_u32() const && noexcept{return std::move(std::as_const(value->u32));}
 std::array<std::int64_t,3> copy_i64() const & noexcept{return value->i64;}
 const std::array<std::int64_t,3>& read_i64() const & noexcept{return value->i64;}
 std::array<std::int64_t,3>& ref_i64() & noexcept{return value->i64;}
 std::array<std::int64_t,3>&& take_i64() && noexcept{return std::move(value->i64);}
 const std::array<std::int64_t,3>&& inspect_i64() const && noexcept{return std::move(std::as_const(value->i64));}
 std::array<std::uint64_t,3> copy_u64() const & noexcept{return value->u64;}
 const std::array<std::uint64_t,3>& read_u64() const & noexcept{return value->u64;}
 std::array<std::uint64_t,3>& ref_u64() & noexcept{return value->u64;}
 std::array<std::uint64_t,3>&& take_u64() && noexcept{return std::move(value->u64);}
 const std::array<std::uint64_t,3>&& inspect_u64() const && noexcept{return std::move(std::as_const(value->u64));}
 std::array<float,3> copy_f32() const & noexcept{return value->f32;}
 const std::array<float,3>& read_f32() const & noexcept{return value->f32;}
 std::array<float,3>& ref_f32() & noexcept{return value->f32;}
 std::array<float,3>&& take_f32() && noexcept{return std::move(value->f32);}
 const std::array<float,3>&& inspect_f32() const && noexcept{return std::move(std::as_const(value->f32));}
 std::array<double,3> copy_f64() const & noexcept{return value->f64;}
 const std::array<double,3>& read_f64() const & noexcept{return value->f64;}
 std::array<double,3>& ref_f64() & noexcept{return value->f64;}
 std::array<double,3>&& take_f64() && noexcept{return std::move(value->f64);}
 const std::array<double,3>&& inspect_f64() const && noexcept{return std::move(std::as_const(value->f64));}
 std::array<volatile_mode,3> copy_mode() const & noexcept{return value->mode;}
 const std::array<volatile_mode,3>& read_mode() const & noexcept{return value->mode;}
 std::array<volatile_mode,3>& ref_mode() & noexcept{return value->mode;}
 std::array<volatile_mode,3>&& take_mode() && noexcept{return std::move(value->mode);}
 const std::array<volatile_mode,3>&& inspect_mode() const && noexcept{return std::move(std::as_const(value->mode));}
 void replace(Words input) & noexcept{value->u64=input;}
 const Nested& nested() const & noexcept{return value->nested;}
 const Empty& empty() const & noexcept{return value->empty;}
 const Payload& data() const & noexcept{return *value;}
};
using Alias=Grid;
// @borrows(value)
inline const Words& read(const Alias& value) noexcept{return value.data().u64;}
// @borrows(value)
inline Words&& take(Grid&& value) noexcept{return std::move(value.ref_u64());}
// @borrows(value)
inline Words mix(const Grid& value,const Words& input) noexcept{return {value.data().u64[0]+input[0],value.data().u64[1]+input[1],value.data().u64[2]+input[2]};}
inline Words increment(Words input) noexcept{for(auto& v:input)++v;return input;}
class Operations {
public:
 // @borrows(value)
 static Words copy(const Grid& value) noexcept{return value.data().u64;}
};
}
// @koichiro
// @spatial
// @initcheck
