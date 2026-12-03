package cppfrontendtest

const nativeFreeReferenceCPP = `// @contract as_const { borrows: $1 }
#include <array>
#include <bit>
#include <iostream>
// @moves(value)
static bool copy_take_boolean(free_ref_results::Number value){return free_ref_results::take_boolean(std::move(value));}
// @moves(value)
static bool copy_inspect_boolean(free_ref_results::Number value){return free_ref_results::inspect_boolean(std::move(std::as_const(value)));}
// @moves(value)
static std::int8_t copy_take_i8(free_ref_results::Number value){return free_ref_results::take_i8(std::move(value));}
// @moves(value)
static std::int8_t copy_inspect_i8(free_ref_results::Number value){return free_ref_results::inspect_i8(std::move(std::as_const(value)));}
// @moves(value)
static std::uint8_t copy_take_u8(free_ref_results::Number value){return free_ref_results::take_u8(std::move(value));}
// @moves(value)
static std::uint8_t copy_inspect_u8(free_ref_results::Number value){return free_ref_results::inspect_u8(std::move(std::as_const(value)));}
// @moves(value)
static std::int16_t copy_take_i16(free_ref_results::Number value){return free_ref_results::take_i16(std::move(value));}
// @moves(value)
static std::int16_t copy_inspect_i16(free_ref_results::Number value){return free_ref_results::inspect_i16(std::move(std::as_const(value)));}
// @moves(value)
static std::uint16_t copy_take_u16(free_ref_results::Number value){return free_ref_results::take_u16(std::move(value));}
// @moves(value)
static std::uint16_t copy_inspect_u16(free_ref_results::Number value){return free_ref_results::inspect_u16(std::move(std::as_const(value)));}
// @moves(value)
static std::int32_t copy_take_i32(free_ref_results::Number value){return free_ref_results::take_i32(std::move(value));}
// @moves(value)
static std::int32_t copy_inspect_i32(free_ref_results::Number value){return free_ref_results::inspect_i32(std::move(std::as_const(value)));}
// @moves(value)
static std::uint32_t copy_take_u32(free_ref_results::Number value){return free_ref_results::take_u32(std::move(value));}
// @moves(value)
static std::uint32_t copy_inspect_u32(free_ref_results::Number value){return free_ref_results::inspect_u32(std::move(std::as_const(value)));}
// @moves(value)
static std::int64_t copy_take_i64(free_ref_results::Number value){return free_ref_results::take_i64(std::move(value));}
// @moves(value)
static std::int64_t copy_inspect_i64(free_ref_results::Number value){return free_ref_results::inspect_i64(std::move(std::as_const(value)));}
// @moves(value)
static std::uint64_t copy_take_u64(free_ref_results::Number value){return free_ref_results::take_u64(std::move(value));}
// @moves(value)
static std::uint64_t copy_inspect_u64(free_ref_results::Number value){return free_ref_results::inspect_u64(std::move(std::as_const(value)));}
// @moves(value)
static float copy_take_f32(free_ref_results::Number value){return free_ref_results::take_f32(std::move(value));}
// @moves(value)
static float copy_inspect_f32(free_ref_results::Number value){return free_ref_results::inspect_f32(std::move(std::as_const(value)));}
// @moves(value)
static double copy_take_f64(free_ref_results::Number value){return free_ref_results::take_f64(std::move(value));}
// @moves(value)
static double copy_inspect_f64(free_ref_results::Number value){return free_ref_results::inspect_f64(std::move(std::as_const(value)));}
// @moves(value)
static free_ref_results::Mode copy_take_mode(free_ref_results::Number value){return free_ref_results::take_mode(std::move(value));}
// @moves(value)
static free_ref_results::Mode copy_inspect_mode(free_ref_results::Number value){return free_ref_results::inspect_mode(std::move(std::as_const(value)));}
// @moves(value)
static std::uint64_t copy_static(free_ref_results::Number value){return free_ref_results::Operations::take(std::move(value));}
// @moves(value)
static std::uint64_t copy_stable(free_ref_results::Number value){return free_ref_results::stable(std::move(value));}
// @moves(a)
// @moves(b)
static std::uint64_t copy_pick(free_ref_results::Number a,free_ref_results::Number b,bool first){return free_ref_results::pick(std::move(a),std::move(b),first);}
struct FreeReferenceResult{std::array<std::uint64_t,48> words;std::array<float,4> narrow;std::array<double,4> wide;std::array<std::uint64_t,3> state;};
static FreeReferenceResult native_free_reference(std::uint64_t x,std::uint64_t y){
 using namespace free_ref_results;reset();FreeReferenceResult out{};
 {Number a(x);
 out.words[0]=free_ref_results::read_boolean(std::as_const(a))?UINT64_C(1):UINT64_C(0);
 out.words[1]=free_ref_results::ref_boolean(a)?UINT64_C(1):UINT64_C(0);
 Number owner_take_boolean(x);
 out.words[2]=copy_take_boolean(std::move(owner_take_boolean))?UINT64_C(1):UINT64_C(0);
 Number owner_inspect_boolean(x);
 out.words[3]=copy_inspect_boolean(std::move(owner_inspect_boolean))?UINT64_C(1):UINT64_C(0);
 out.words[4]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::read_i8(std::as_const(a))));
 out.words[5]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::ref_i8(a)));
 Number owner_take_i8(x);
 out.words[6]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_take_i8(std::move(owner_take_i8))));
 Number owner_inspect_i8(x);
 out.words[7]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_inspect_i8(std::move(owner_inspect_i8))));
 out.words[8]=static_cast<std::uint64_t>(free_ref_results::read_u8(std::as_const(a)));
 out.words[9]=static_cast<std::uint64_t>(free_ref_results::ref_u8(a));
 Number owner_take_u8(x);
 out.words[10]=static_cast<std::uint64_t>(copy_take_u8(std::move(owner_take_u8)));
 Number owner_inspect_u8(x);
 out.words[11]=static_cast<std::uint64_t>(copy_inspect_u8(std::move(owner_inspect_u8)));
 out.words[12]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::read_i16(std::as_const(a))));
 out.words[13]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::ref_i16(a)));
 Number owner_take_i16(x);
 out.words[14]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_take_i16(std::move(owner_take_i16))));
 Number owner_inspect_i16(x);
 out.words[15]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_inspect_i16(std::move(owner_inspect_i16))));
 out.words[16]=static_cast<std::uint64_t>(free_ref_results::read_u16(std::as_const(a)));
 out.words[17]=static_cast<std::uint64_t>(free_ref_results::ref_u16(a));
 Number owner_take_u16(x);
 out.words[18]=static_cast<std::uint64_t>(copy_take_u16(std::move(owner_take_u16)));
 Number owner_inspect_u16(x);
 out.words[19]=static_cast<std::uint64_t>(copy_inspect_u16(std::move(owner_inspect_u16)));
 out.words[20]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::read_i32(std::as_const(a))));
 out.words[21]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::ref_i32(a)));
 Number owner_take_i32(x);
 out.words[22]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_take_i32(std::move(owner_take_i32))));
 Number owner_inspect_i32(x);
 out.words[23]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_inspect_i32(std::move(owner_inspect_i32))));
 out.words[24]=static_cast<std::uint64_t>(free_ref_results::read_u32(std::as_const(a)));
 out.words[25]=static_cast<std::uint64_t>(free_ref_results::ref_u32(a));
 Number owner_take_u32(x);
 out.words[26]=static_cast<std::uint64_t>(copy_take_u32(std::move(owner_take_u32)));
 Number owner_inspect_u32(x);
 out.words[27]=static_cast<std::uint64_t>(copy_inspect_u32(std::move(owner_inspect_u32)));
 out.words[28]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::read_i64(std::as_const(a))));
 out.words[29]=static_cast<std::uint64_t>(static_cast<std::int64_t>(free_ref_results::ref_i64(a)));
 Number owner_take_i64(x);
 out.words[30]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_take_i64(std::move(owner_take_i64))));
 Number owner_inspect_i64(x);
 out.words[31]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_inspect_i64(std::move(owner_inspect_i64))));
 out.words[32]=static_cast<std::uint64_t>(free_ref_results::read_u64(std::as_const(a)));
 out.words[33]=static_cast<std::uint64_t>(free_ref_results::ref_u64(a));
 Number owner_take_u64(x);
 out.words[34]=static_cast<std::uint64_t>(copy_take_u64(std::move(owner_take_u64)));
 Number owner_inspect_u64(x);
 out.words[35]=static_cast<std::uint64_t>(copy_inspect_u64(std::move(owner_inspect_u64)));
 out.narrow[0]=free_ref_results::read_f32(std::as_const(a));
 out.narrow[1]=free_ref_results::ref_f32(a);
 Number owner_take_f32(x);
 out.narrow[2]=copy_take_f32(std::move(owner_take_f32));
 Number owner_inspect_f32(x);
 out.narrow[3]=copy_inspect_f32(std::move(owner_inspect_f32));
 out.wide[0]=free_ref_results::read_f64(std::as_const(a));
 out.wide[1]=free_ref_results::ref_f64(a);
 Number owner_take_f64(x);
 out.wide[2]=copy_take_f64(std::move(owner_take_f64));
 Number owner_inspect_f64(x);
 out.wide[3]=copy_inspect_f64(std::move(owner_inspect_f64));
 out.words[36]=static_cast<std::uint64_t>(free_ref_results::read_mode(std::as_const(a)));
 out.words[37]=static_cast<std::uint64_t>(free_ref_results::ref_mode(a));
 Number owner_take_mode(x);
 out.words[38]=static_cast<std::uint64_t>(copy_take_mode(std::move(owner_take_mode)));
 Number owner_inspect_mode(x);
 out.words[39]=static_cast<std::uint64_t>(copy_inspect_mode(std::move(owner_inspect_mode)));
 const auto saved=bump(a,y);bump(a,7);const auto after=Operations::read(a);
 Number b(y);const bool first=(y&1)!=0;const auto chosen=choose(std::as_const(a),std::as_const(b),first);const auto changed=choose(a,b,first);bump(b,3);const auto after_b=read_u64(b);
 Number c(x+1),d(y+2);const auto picked=copy_pick(std::move(c),std::move(d),first);
 Number e(x+3);const auto stable_value=copy_stable(std::move(e));Number f(x+4);const auto finished=copy_static(std::move(f));
 out.words[40]=saved;out.words[41]=after;out.words[42]=chosen;out.words[43]=changed;out.words[44]=after_b;out.words[45]=picked;out.words[46]=stable_value;out.words[47]=finished;}
 out.state={live_count(),created_count(),released_count()};return out;
}
`
