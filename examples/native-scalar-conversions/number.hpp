#pragma once
// @koichiro
#include <bit>
#include <cstdint>
#include <memory>
#include <utility>
namespace scalar_conversions {
inline std::uint64_t live=0,created=0,released=0;
inline void reset() noexcept{live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
// @raii
class Number {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Number(std::uint64_t n) noexcept:value(std::make_unique<std::uint64_t>(n)){++live;++created;}
 Number(const Number&)=delete;Number& operator=(const Number&)=delete;
 Number(Number&& other) noexcept:value(std::move(other.value)){}
 Number& operator=(Number&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);}return *this;}
 ~Number() noexcept{if(value){--live;++released;}}
 explicit operator bool() const & noexcept{return *value!=0;}
 explicit operator std::int8_t() const & noexcept{return std::bit_cast<std::int8_t>(static_cast<std::uint8_t>(*value));}
 explicit operator std::uint8_t() const & noexcept{return static_cast<std::uint8_t>(*value);}
 explicit operator std::int16_t() const & noexcept{return std::bit_cast<std::int16_t>(static_cast<std::uint16_t>(*value));}
 explicit operator std::uint16_t() const & noexcept{return static_cast<std::uint16_t>(*value);}
 explicit operator std::int32_t() const & noexcept{return std::bit_cast<std::int32_t>(static_cast<std::uint32_t>(*value));}
 explicit operator std::uint32_t() const & noexcept{return static_cast<std::uint32_t>(*value);}
 explicit operator std::int64_t() const & noexcept{return std::bit_cast<std::int64_t>(*value);}
 explicit operator std::uint64_t() const & noexcept{return *value;}
 explicit operator float() const & noexcept{return static_cast<float>(*value%65536)*0.25f;}
 explicit operator double() const & noexcept{return static_cast<double>(*value%1048576)*0.125;}
 explicit operator std::uint64_t() & noexcept{*value+=7;return *value;}
 explicit operator std::uint64_t() && noexcept{return *value+11;}
 explicit operator std::uint64_t() const && noexcept{return *value+13;}
};
using Alias=Number;
class Throwing{public:explicit operator std::uint64_t() const {return 1;}};
class Deleted{public:explicit operator std::uint64_t() const noexcept=delete;};
class Hidden{explicit operator std::uint64_t() const noexcept{return 1;}};
}
// @koichiro
// @spatial
// @initcheck
