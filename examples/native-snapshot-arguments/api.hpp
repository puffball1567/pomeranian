#pragma once
// @koichiro
#include <array>
#include <bit>
#include <cstdint>
#include <memory>
#include <utility>
namespace snapshot_arguments {
enum class Mode:std::uint8_t{zero,one,two,three};
using Words=std::array<std::uint64_t,3>;
using Frozen=const Words;
using Nested=std::array<std::array<std::uint64_t,2>,2>;
using Empty=std::array<std::uint8_t,0>;
inline std::uint64_t live=0,created=0,released=0,moves=0,const_moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;const_moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
inline std::uint64_t const_move_count() noexcept{return const_moves;}
inline float from_f32(std::uint32_t bits) noexcept{return std::bit_cast<float>(bits);}
inline double from_f64(std::uint64_t bits) noexcept{return std::bit_cast<double>(bits);}
inline std::uint32_t bits_f32(float value) noexcept{return std::bit_cast<std::uint32_t>(value);}
inline std::uint64_t bits_f64(double value) noexcept{return std::bit_cast<std::uint64_t>(value);}
// @raii
class Carrier {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Carrier(Words&& input) noexcept:value(std::make_unique<std::uint64_t>(input[0])){input={};++live;++created;++moves;}
 explicit Carrier(Frozen&& input) noexcept:value(std::make_unique<std::uint64_t>(input[0])){++live;++created;++const_moves;}
 Carrier(const Carrier&)=delete;Carrier& operator=(const Carrier&)=delete;
 Carrier(Carrier&& other) noexcept:value(std::move(other.value)){}
 Carrier& operator=(Carrier&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);}return *this;}
 ~Carrier() noexcept{if(value){--live;++released;}}
 std::uint64_t read() const & noexcept{return *value;}
 static Carrier create(Words&& input) noexcept{return Carrier(std::move(input));}
 static Carrier create(Frozen&& input) noexcept{return Carrier(std::move(input));}
 std::uint64_t scalar(bool&& input) & noexcept{const auto out=static_cast<std::uint64_t>(input);input={};++moves;return out;}
 std::uint64_t scalar(const bool&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(input);}
 std::array<bool,3> array(std::array<bool,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<bool,3> array(const std::array<bool,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::int8_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(static_cast<std::int64_t>(input));input={};++moves;return out;}
 std::uint64_t scalar(const std::int8_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(static_cast<std::int64_t>(input));}
 std::array<std::int8_t,3> array(std::array<std::int8_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::int8_t,3> array(const std::array<std::int8_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::uint8_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(input);input={};++moves;return out;}
 std::uint64_t scalar(const std::uint8_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(input);}
 std::array<std::uint8_t,3> array(std::array<std::uint8_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::uint8_t,3> array(const std::array<std::uint8_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::int16_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(static_cast<std::int64_t>(input));input={};++moves;return out;}
 std::uint64_t scalar(const std::int16_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(static_cast<std::int64_t>(input));}
 std::array<std::int16_t,3> array(std::array<std::int16_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::int16_t,3> array(const std::array<std::int16_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::uint16_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(input);input={};++moves;return out;}
 std::uint64_t scalar(const std::uint16_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(input);}
 std::array<std::uint16_t,3> array(std::array<std::uint16_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::uint16_t,3> array(const std::array<std::uint16_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::int32_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(static_cast<std::int64_t>(input));input={};++moves;return out;}
 std::uint64_t scalar(const std::int32_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(static_cast<std::int64_t>(input));}
 std::array<std::int32_t,3> array(std::array<std::int32_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::int32_t,3> array(const std::array<std::int32_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::uint32_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(input);input={};++moves;return out;}
 std::uint64_t scalar(const std::uint32_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(input);}
 std::array<std::uint32_t,3> array(std::array<std::uint32_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::uint32_t,3> array(const std::array<std::uint32_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::int64_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(static_cast<std::int64_t>(input));input={};++moves;return out;}
 std::uint64_t scalar(const std::int64_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(static_cast<std::int64_t>(input));}
 std::array<std::int64_t,3> array(std::array<std::int64_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::int64_t,3> array(const std::array<std::int64_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(std::uint64_t&& input) & noexcept{const auto out=static_cast<std::uint64_t>(input);input={};++moves;return out;}
 std::uint64_t scalar(const std::uint64_t&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(input);}
 std::array<std::uint64_t,3> array(std::array<std::uint64_t,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<std::uint64_t,3> array(const std::array<std::uint64_t,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(float&& input) & noexcept{const auto out=bits_f32(input);input={};++moves;return out;}
 std::uint64_t scalar(const float&& input) & noexcept{++const_moves;return bits_f32(input);}
 std::array<float,3> array(std::array<float,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<float,3> array(const std::array<float,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(double&& input) & noexcept{const auto out=bits_f64(input);input={};++moves;return out;}
 std::uint64_t scalar(const double&& input) & noexcept{++const_moves;return bits_f64(input);}
 std::array<double,3> array(std::array<double,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<double,3> array(const std::array<double,3>&& input) & noexcept{++const_moves;return input;}
 std::uint64_t scalar(Mode&& input) & noexcept{const auto out=static_cast<std::uint64_t>(input);input={};++moves;return out;}
 std::uint64_t scalar(const Mode&& input) & noexcept{++const_moves;return static_cast<std::uint64_t>(input);}
 std::array<Mode,3> array(std::array<Mode,3>&& input) & noexcept{auto out=input;input={};++moves;return out;}
 std::array<Mode,3> array(const std::array<Mode,3>&& input) & noexcept{++const_moves;return input;}
 Nested nested(Nested&& input) & noexcept{auto out=input;input={};++moves;return out;}
 Nested nested(const Nested&& input) & noexcept{++const_moves;return input;}
 Empty empty(Empty&& input) & noexcept{++moves;return input;}
 Empty empty(const Empty&& input) & noexcept{++const_moves;return input;}
 Words replace(Words&& input) & noexcept{*value=input[0];auto out=input;input={};++moves;return out;}
 Words replace(Frozen&& input) & noexcept{*value=input[0];++const_moves;return input;}
 void mutable_input(Words&) & noexcept{}
 void volatile_input(volatile Words&&) & noexcept{}
 void throwing(Words&&) & {}
 void deleted(Words&&) & noexcept=delete;
private:
 void hidden(Words&&) & noexcept{}
};
// @borrows(owner)
inline Words replace(Carrier& owner,Words&& input) noexcept{return owner.replace(std::move(input));}
// @borrows(owner)
inline Words replace(Carrier& owner,Frozen&& input) noexcept{return owner.replace(std::move(input));}
}
// @koichiro
// @spatial
// @initcheck
