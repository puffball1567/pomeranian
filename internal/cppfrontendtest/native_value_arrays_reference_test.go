package cppfrontendtest

const nativeValueArrayCPP = `// @contract as_const { borrows: $1 }
#include <array>
#include <bit>
#include <iostream>
// @moves(value)
static std::array<bool,3> copied_take_b(native_arrays::Grid value){return std::move(value).take_b();}
// @moves(value)
static std::array<bool,3> copied_inspect_b(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_b();}
// @moves(value)
static std::array<std::int8_t,3> copied_take_i8(native_arrays::Grid value){return std::move(value).take_i8();}
// @moves(value)
static std::array<std::int8_t,3> copied_inspect_i8(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_i8();}
// @moves(value)
static std::array<std::uint8_t,3> copied_take_u8(native_arrays::Grid value){return std::move(value).take_u8();}
// @moves(value)
static std::array<std::uint8_t,3> copied_inspect_u8(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_u8();}
// @moves(value)
static std::array<std::int16_t,3> copied_take_i16(native_arrays::Grid value){return std::move(value).take_i16();}
// @moves(value)
static std::array<std::int16_t,3> copied_inspect_i16(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_i16();}
// @moves(value)
static std::array<std::uint16_t,3> copied_take_u16(native_arrays::Grid value){return std::move(value).take_u16();}
// @moves(value)
static std::array<std::uint16_t,3> copied_inspect_u16(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_u16();}
// @moves(value)
static std::array<std::int32_t,3> copied_take_i32(native_arrays::Grid value){return std::move(value).take_i32();}
// @moves(value)
static std::array<std::int32_t,3> copied_inspect_i32(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_i32();}
// @moves(value)
static std::array<std::uint32_t,3> copied_take_u32(native_arrays::Grid value){return std::move(value).take_u32();}
// @moves(value)
static std::array<std::uint32_t,3> copied_inspect_u32(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_u32();}
// @moves(value)
static std::array<std::int64_t,3> copied_take_i64(native_arrays::Grid value){return std::move(value).take_i64();}
// @moves(value)
static std::array<std::int64_t,3> copied_inspect_i64(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_i64();}
// @moves(value)
static std::array<std::uint64_t,3> copied_take_u64(native_arrays::Grid value){return std::move(value).take_u64();}
// @moves(value)
static std::array<std::uint64_t,3> copied_inspect_u64(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_u64();}
// @moves(value)
static std::array<float,3> copied_take_f32(native_arrays::Grid value){return std::move(value).take_f32();}
// @moves(value)
static std::array<float,3> copied_inspect_f32(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_f32();}
// @moves(value)
static std::array<double,3> copied_take_f64(native_arrays::Grid value){return std::move(value).take_f64();}
// @moves(value)
static std::array<double,3> copied_inspect_f64(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_f64();}
// @moves(value)
static std::array<native_arrays::volatile_mode,3> copied_take_mode(native_arrays::Grid value){return std::move(value).take_mode();}
// @moves(value)
static std::array<native_arrays::volatile_mode,3> copied_inspect_mode(native_arrays::Grid value){return std::move(std::as_const(value)).inspect_mode();}
// @moves(value)
static native_arrays::Words copied_free(native_arrays::Grid value){return native_arrays::take(std::move(value));}
struct ArrayReferenceResult{std::array<std::uint64_t,175> words;std::array<float,15> narrow;std::array<double,15> wide;native_arrays::Empty empty;std::array<std::uint64_t,3> state;};
static ArrayReferenceResult native_array_reference(std::uint64_t x,std::uint64_t y){
 using namespace native_arrays;reset();ArrayReferenceResult out{};
 {Grid a(x);
 const auto copy_b=std::as_const(a).copy_b();
 const auto read_b=std::as_const(a).read_b();
 const auto ref_b=a.ref_b();
 Grid owner_take_b(x);const auto take_b=copied_take_b(std::move(owner_take_b));
 Grid owner_inspect_b(x);const auto inspect_b=copied_inspect_b(std::move(owner_inspect_b));
 const auto copy_i8=std::as_const(a).copy_i8();
 const auto read_i8=std::as_const(a).read_i8();
 const auto ref_i8=a.ref_i8();
 Grid owner_take_i8(x);const auto take_i8=copied_take_i8(std::move(owner_take_i8));
 Grid owner_inspect_i8(x);const auto inspect_i8=copied_inspect_i8(std::move(owner_inspect_i8));
 const auto copy_u8=std::as_const(a).copy_u8();
 const auto read_u8=std::as_const(a).read_u8();
 const auto ref_u8=a.ref_u8();
 Grid owner_take_u8(x);const auto take_u8=copied_take_u8(std::move(owner_take_u8));
 Grid owner_inspect_u8(x);const auto inspect_u8=copied_inspect_u8(std::move(owner_inspect_u8));
 const auto copy_i16=std::as_const(a).copy_i16();
 const auto read_i16=std::as_const(a).read_i16();
 const auto ref_i16=a.ref_i16();
 Grid owner_take_i16(x);const auto take_i16=copied_take_i16(std::move(owner_take_i16));
 Grid owner_inspect_i16(x);const auto inspect_i16=copied_inspect_i16(std::move(owner_inspect_i16));
 const auto copy_u16=std::as_const(a).copy_u16();
 const auto read_u16=std::as_const(a).read_u16();
 const auto ref_u16=a.ref_u16();
 Grid owner_take_u16(x);const auto take_u16=copied_take_u16(std::move(owner_take_u16));
 Grid owner_inspect_u16(x);const auto inspect_u16=copied_inspect_u16(std::move(owner_inspect_u16));
 const auto copy_i32=std::as_const(a).copy_i32();
 const auto read_i32=std::as_const(a).read_i32();
 const auto ref_i32=a.ref_i32();
 Grid owner_take_i32(x);const auto take_i32=copied_take_i32(std::move(owner_take_i32));
 Grid owner_inspect_i32(x);const auto inspect_i32=copied_inspect_i32(std::move(owner_inspect_i32));
 const auto copy_u32=std::as_const(a).copy_u32();
 const auto read_u32=std::as_const(a).read_u32();
 const auto ref_u32=a.ref_u32();
 Grid owner_take_u32(x);const auto take_u32=copied_take_u32(std::move(owner_take_u32));
 Grid owner_inspect_u32(x);const auto inspect_u32=copied_inspect_u32(std::move(owner_inspect_u32));
 const auto copy_i64=std::as_const(a).copy_i64();
 const auto read_i64=std::as_const(a).read_i64();
 const auto ref_i64=a.ref_i64();
 Grid owner_take_i64(x);const auto take_i64=copied_take_i64(std::move(owner_take_i64));
 Grid owner_inspect_i64(x);const auto inspect_i64=copied_inspect_i64(std::move(owner_inspect_i64));
 const auto copy_u64=std::as_const(a).copy_u64();
 const auto read_u64=std::as_const(a).read_u64();
 const auto ref_u64=a.ref_u64();
 Grid owner_take_u64(x);const auto take_u64=copied_take_u64(std::move(owner_take_u64));
 Grid owner_inspect_u64(x);const auto inspect_u64=copied_inspect_u64(std::move(owner_inspect_u64));
 const auto copy_f32=std::as_const(a).copy_f32();
 const auto read_f32=std::as_const(a).read_f32();
 const auto ref_f32=a.ref_f32();
 Grid owner_take_f32(x);const auto take_f32=copied_take_f32(std::move(owner_take_f32));
 Grid owner_inspect_f32(x);const auto inspect_f32=copied_inspect_f32(std::move(owner_inspect_f32));
 const auto copy_f64=std::as_const(a).copy_f64();
 const auto read_f64=std::as_const(a).read_f64();
 const auto ref_f64=a.ref_f64();
 Grid owner_take_f64(x);const auto take_f64=copied_take_f64(std::move(owner_take_f64));
 Grid owner_inspect_f64(x);const auto inspect_f64=copied_inspect_f64(std::move(owner_inspect_f64));
 const auto copy_mode=std::as_const(a).copy_mode();
 const auto read_mode=std::as_const(a).read_mode();
 const auto ref_mode=a.ref_mode();
 Grid owner_take_mode(x);const auto take_mode=copied_take_mode(std::move(owner_take_mode));
 Grid owner_inspect_mode(x);const auto inspect_mode=copied_inspect_mode(std::move(owner_inspect_mode));
 Words input{x,y,x+y};Grid d(input);++input[0];const auto initial=read(d);d.replace(Words{y,x,x^y});const auto replacement=Operations::copy(d);
 auto local=std::as_const(d).read_u64();++local[0];const auto after=std::as_const(d).read_u64();
 const auto incremented=increment(Words{y,x,x^y});const auto mixed=mix(std::as_const(a),Words{y,x,x^y});
 Grid e(Words{y,x,x^y});const auto taken=copied_free(std::move(e));const auto nested=std::as_const(a).nested();out.empty=std::as_const(a).empty();
 out.words={copy_b[0]?UINT64_C(1):UINT64_C(0),copy_b[1]?UINT64_C(1):UINT64_C(0),copy_b[2]?UINT64_C(1):UINT64_C(0),read_b[0]?UINT64_C(1):UINT64_C(0),read_b[1]?UINT64_C(1):UINT64_C(0),read_b[2]?UINT64_C(1):UINT64_C(0),ref_b[0]?UINT64_C(1):UINT64_C(0),ref_b[1]?UINT64_C(1):UINT64_C(0),ref_b[2]?UINT64_C(1):UINT64_C(0),take_b[0]?UINT64_C(1):UINT64_C(0),take_b[1]?UINT64_C(1):UINT64_C(0),take_b[2]?UINT64_C(1):UINT64_C(0),inspect_b[0]?UINT64_C(1):UINT64_C(0),inspect_b[1]?UINT64_C(1):UINT64_C(0),inspect_b[2]?UINT64_C(1):UINT64_C(0),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i8[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i8[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i8[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i8[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i8[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i8[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i8[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i8[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i8[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i8[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i8[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i8[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i8[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i8[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i8[2])),static_cast<std::uint64_t>(copy_u8[0]),static_cast<std::uint64_t>(copy_u8[1]),static_cast<std::uint64_t>(copy_u8[2]),static_cast<std::uint64_t>(read_u8[0]),static_cast<std::uint64_t>(read_u8[1]),static_cast<std::uint64_t>(read_u8[2]),static_cast<std::uint64_t>(ref_u8[0]),static_cast<std::uint64_t>(ref_u8[1]),static_cast<std::uint64_t>(ref_u8[2]),static_cast<std::uint64_t>(take_u8[0]),static_cast<std::uint64_t>(take_u8[1]),static_cast<std::uint64_t>(take_u8[2]),static_cast<std::uint64_t>(inspect_u8[0]),static_cast<std::uint64_t>(inspect_u8[1]),static_cast<std::uint64_t>(inspect_u8[2]),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i16[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i16[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i16[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i16[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i16[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i16[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i16[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i16[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i16[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i16[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i16[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i16[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i16[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i16[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i16[2])),static_cast<std::uint64_t>(copy_u16[0]),static_cast<std::uint64_t>(copy_u16[1]),static_cast<std::uint64_t>(copy_u16[2]),static_cast<std::uint64_t>(read_u16[0]),static_cast<std::uint64_t>(read_u16[1]),static_cast<std::uint64_t>(read_u16[2]),static_cast<std::uint64_t>(ref_u16[0]),static_cast<std::uint64_t>(ref_u16[1]),static_cast<std::uint64_t>(ref_u16[2]),static_cast<std::uint64_t>(take_u16[0]),static_cast<std::uint64_t>(take_u16[1]),static_cast<std::uint64_t>(take_u16[2]),static_cast<std::uint64_t>(inspect_u16[0]),static_cast<std::uint64_t>(inspect_u16[1]),static_cast<std::uint64_t>(inspect_u16[2]),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i32[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i32[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i32[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i32[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i32[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i32[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i32[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i32[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i32[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i32[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i32[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i32[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i32[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i32[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i32[2])),static_cast<std::uint64_t>(copy_u32[0]),static_cast<std::uint64_t>(copy_u32[1]),static_cast<std::uint64_t>(copy_u32[2]),static_cast<std::uint64_t>(read_u32[0]),static_cast<std::uint64_t>(read_u32[1]),static_cast<std::uint64_t>(read_u32[2]),static_cast<std::uint64_t>(ref_u32[0]),static_cast<std::uint64_t>(ref_u32[1]),static_cast<std::uint64_t>(ref_u32[2]),static_cast<std::uint64_t>(take_u32[0]),static_cast<std::uint64_t>(take_u32[1]),static_cast<std::uint64_t>(take_u32[2]),static_cast<std::uint64_t>(inspect_u32[0]),static_cast<std::uint64_t>(inspect_u32[1]),static_cast<std::uint64_t>(inspect_u32[2]),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i64[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i64[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_i64[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i64[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i64[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(read_i64[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i64[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i64[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(ref_i64[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i64[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i64[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(take_i64[2])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i64[0])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i64[1])),static_cast<std::uint64_t>(static_cast<std::int64_t>(inspect_i64[2])),static_cast<std::uint64_t>(copy_u64[0]),static_cast<std::uint64_t>(copy_u64[1]),static_cast<std::uint64_t>(copy_u64[2]),static_cast<std::uint64_t>(read_u64[0]),static_cast<std::uint64_t>(read_u64[1]),static_cast<std::uint64_t>(read_u64[2]),static_cast<std::uint64_t>(ref_u64[0]),static_cast<std::uint64_t>(ref_u64[1]),static_cast<std::uint64_t>(ref_u64[2]),static_cast<std::uint64_t>(take_u64[0]),static_cast<std::uint64_t>(take_u64[1]),static_cast<std::uint64_t>(take_u64[2]),static_cast<std::uint64_t>(inspect_u64[0]),static_cast<std::uint64_t>(inspect_u64[1]),static_cast<std::uint64_t>(inspect_u64[2]),static_cast<std::uint64_t>(copy_mode[0]),static_cast<std::uint64_t>(copy_mode[1]),static_cast<std::uint64_t>(copy_mode[2]),static_cast<std::uint64_t>(read_mode[0]),static_cast<std::uint64_t>(read_mode[1]),static_cast<std::uint64_t>(read_mode[2]),static_cast<std::uint64_t>(ref_mode[0]),static_cast<std::uint64_t>(ref_mode[1]),static_cast<std::uint64_t>(ref_mode[2]),static_cast<std::uint64_t>(take_mode[0]),static_cast<std::uint64_t>(take_mode[1]),static_cast<std::uint64_t>(take_mode[2]),static_cast<std::uint64_t>(inspect_mode[0]),static_cast<std::uint64_t>(inspect_mode[1]),static_cast<std::uint64_t>(inspect_mode[2]),initial[0],initial[1],initial[2],replacement[0],replacement[1],replacement[2],local[0],local[1],local[2],after[0],after[1],after[2],incremented[0],incremented[1],incremented[2],mixed[0],mixed[1],mixed[2],taken[0],taken[1],taken[2],nested[0][0],nested[0][1],nested[1][0],nested[1][1]};
 out.narrow={copy_f32[0],copy_f32[1],copy_f32[2],read_f32[0],read_f32[1],read_f32[2],ref_f32[0],ref_f32[1],ref_f32[2],take_f32[0],take_f32[1],take_f32[2],inspect_f32[0],inspect_f32[1],inspect_f32[2]};
 out.wide={copy_f64[0],copy_f64[1],copy_f64[2],read_f64[0],read_f64[1],read_f64[2],ref_f64[0],ref_f64[1],ref_f64[2],take_f64[0],take_f64[1],take_f64[2],inspect_f64[0],inspect_f64[1],inspect_f64[2]};
 }
 out.state={live_count(),created_count(),released_count()};return out;
}
`
