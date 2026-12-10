#pragma once
// @koichiro
#include <array>
#include <bit>
#include <cstdint>
#include <string>
#include <string_view>
#include <utility>
namespace free_values {
enum class Mode:std::uint8_t{zero,one,two,three};
using Nested=std::array<std::array<std::uint64_t,2>,2>;
using Empty=std::array<std::uint8_t,0>;
inline std::uint64_t reads=0,lvalues=0,moves=0,const_moves=0,mutations=0;
inline void reset() noexcept{reads=0;lvalues=0;moves=0;const_moves=0;mutations=0;}
inline std::uint64_t read_count() noexcept{return reads;}
inline std::uint64_t lvalue_count() noexcept{return lvalues;}
inline std::uint64_t move_count() noexcept{return moves;}
inline std::uint64_t const_move_count() noexcept{return const_moves;}
inline std::uint64_t mutation_count() noexcept{return mutations;}
inline float from_f32(std::uint32_t bits) noexcept{return std::bit_cast<float>(bits);}
inline double from_f64(std::uint64_t bits) noexcept{return std::bit_cast<double>(bits);}
inline std::uint32_t bits_f32(float value) noexcept{return std::bit_cast<std::uint32_t>(value);}
inline std::uint64_t bits_f64(double value) noexcept{return std::bit_cast<std::uint64_t>(value);}
inline const bool& read(const bool& input) noexcept{++reads;return input;}
inline bool& lvalue(bool&& input) noexcept{++lvalues;return input;}
inline bool&& move(bool&& input) noexcept{++moves;return std::move(input);}
inline const bool&& const_move(const bool&& input) noexcept{++const_moves;return std::move(input);}
inline bool mutate(bool&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<bool,3>& read(const std::array<bool,3>& input) noexcept{++reads;return input;}
inline std::array<bool,3>& lvalue(std::array<bool,3>&& input) noexcept{++lvalues;return input;}
inline std::array<bool,3>&& move(std::array<bool,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<bool,3>&& const_move(const std::array<bool,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<bool,3> mutate(std::array<bool,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::int8_t& read(const std::int8_t& input) noexcept{++reads;return input;}
inline std::int8_t& lvalue(std::int8_t&& input) noexcept{++lvalues;return input;}
inline std::int8_t&& move(std::int8_t&& input) noexcept{++moves;return std::move(input);}
inline const std::int8_t&& const_move(const std::int8_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::int8_t mutate(std::int8_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::int8_t,3>& read(const std::array<std::int8_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::int8_t,3>& lvalue(std::array<std::int8_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::int8_t,3>&& move(std::array<std::int8_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::int8_t,3>&& const_move(const std::array<std::int8_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::int8_t,3> mutate(std::array<std::int8_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::uint8_t& read(const std::uint8_t& input) noexcept{++reads;return input;}
inline std::uint8_t& lvalue(std::uint8_t&& input) noexcept{++lvalues;return input;}
inline std::uint8_t&& move(std::uint8_t&& input) noexcept{++moves;return std::move(input);}
inline const std::uint8_t&& const_move(const std::uint8_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::uint8_t mutate(std::uint8_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::uint8_t,3>& read(const std::array<std::uint8_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::uint8_t,3>& lvalue(std::array<std::uint8_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::uint8_t,3>&& move(std::array<std::uint8_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::uint8_t,3>&& const_move(const std::array<std::uint8_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::uint8_t,3> mutate(std::array<std::uint8_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::int16_t& read(const std::int16_t& input) noexcept{++reads;return input;}
inline std::int16_t& lvalue(std::int16_t&& input) noexcept{++lvalues;return input;}
inline std::int16_t&& move(std::int16_t&& input) noexcept{++moves;return std::move(input);}
inline const std::int16_t&& const_move(const std::int16_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::int16_t mutate(std::int16_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::int16_t,3>& read(const std::array<std::int16_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::int16_t,3>& lvalue(std::array<std::int16_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::int16_t,3>&& move(std::array<std::int16_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::int16_t,3>&& const_move(const std::array<std::int16_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::int16_t,3> mutate(std::array<std::int16_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::uint16_t& read(const std::uint16_t& input) noexcept{++reads;return input;}
inline std::uint16_t& lvalue(std::uint16_t&& input) noexcept{++lvalues;return input;}
inline std::uint16_t&& move(std::uint16_t&& input) noexcept{++moves;return std::move(input);}
inline const std::uint16_t&& const_move(const std::uint16_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::uint16_t mutate(std::uint16_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::uint16_t,3>& read(const std::array<std::uint16_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::uint16_t,3>& lvalue(std::array<std::uint16_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::uint16_t,3>&& move(std::array<std::uint16_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::uint16_t,3>&& const_move(const std::array<std::uint16_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::uint16_t,3> mutate(std::array<std::uint16_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::int32_t& read(const std::int32_t& input) noexcept{++reads;return input;}
inline std::int32_t& lvalue(std::int32_t&& input) noexcept{++lvalues;return input;}
inline std::int32_t&& move(std::int32_t&& input) noexcept{++moves;return std::move(input);}
inline const std::int32_t&& const_move(const std::int32_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::int32_t mutate(std::int32_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::int32_t,3>& read(const std::array<std::int32_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::int32_t,3>& lvalue(std::array<std::int32_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::int32_t,3>&& move(std::array<std::int32_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::int32_t,3>&& const_move(const std::array<std::int32_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::int32_t,3> mutate(std::array<std::int32_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::uint32_t& read(const std::uint32_t& input) noexcept{++reads;return input;}
inline std::uint32_t& lvalue(std::uint32_t&& input) noexcept{++lvalues;return input;}
inline std::uint32_t&& move(std::uint32_t&& input) noexcept{++moves;return std::move(input);}
inline const std::uint32_t&& const_move(const std::uint32_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::uint32_t mutate(std::uint32_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::uint32_t,3>& read(const std::array<std::uint32_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::uint32_t,3>& lvalue(std::array<std::uint32_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::uint32_t,3>&& move(std::array<std::uint32_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::uint32_t,3>&& const_move(const std::array<std::uint32_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::uint32_t,3> mutate(std::array<std::uint32_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::int64_t& read(const std::int64_t& input) noexcept{++reads;return input;}
inline std::int64_t& lvalue(std::int64_t&& input) noexcept{++lvalues;return input;}
inline std::int64_t&& move(std::int64_t&& input) noexcept{++moves;return std::move(input);}
inline const std::int64_t&& const_move(const std::int64_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::int64_t mutate(std::int64_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::int64_t,3>& read(const std::array<std::int64_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::int64_t,3>& lvalue(std::array<std::int64_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::int64_t,3>&& move(std::array<std::int64_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::int64_t,3>&& const_move(const std::array<std::int64_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::int64_t,3> mutate(std::array<std::int64_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::uint64_t& read(const std::uint64_t& input) noexcept{++reads;return input;}
inline std::uint64_t& lvalue(std::uint64_t&& input) noexcept{++lvalues;return input;}
inline std::uint64_t&& move(std::uint64_t&& input) noexcept{++moves;return std::move(input);}
inline const std::uint64_t&& const_move(const std::uint64_t&& input) noexcept{++const_moves;return std::move(input);}
inline std::uint64_t mutate(std::uint64_t&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<std::uint64_t,3>& read(const std::array<std::uint64_t,3>& input) noexcept{++reads;return input;}
inline std::array<std::uint64_t,3>& lvalue(std::array<std::uint64_t,3>&& input) noexcept{++lvalues;return input;}
inline std::array<std::uint64_t,3>&& move(std::array<std::uint64_t,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<std::uint64_t,3>&& const_move(const std::array<std::uint64_t,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<std::uint64_t,3> mutate(std::array<std::uint64_t,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const float& read(const float& input) noexcept{++reads;return input;}
inline float& lvalue(float&& input) noexcept{++lvalues;return input;}
inline float&& move(float&& input) noexcept{++moves;return std::move(input);}
inline const float&& const_move(const float&& input) noexcept{++const_moves;return std::move(input);}
inline float mutate(float&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<float,3>& read(const std::array<float,3>& input) noexcept{++reads;return input;}
inline std::array<float,3>& lvalue(std::array<float,3>&& input) noexcept{++lvalues;return input;}
inline std::array<float,3>&& move(std::array<float,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<float,3>&& const_move(const std::array<float,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<float,3> mutate(std::array<float,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const double& read(const double& input) noexcept{++reads;return input;}
inline double& lvalue(double&& input) noexcept{++lvalues;return input;}
inline double&& move(double&& input) noexcept{++moves;return std::move(input);}
inline const double&& const_move(const double&& input) noexcept{++const_moves;return std::move(input);}
inline double mutate(double&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<double,3>& read(const std::array<double,3>& input) noexcept{++reads;return input;}
inline std::array<double,3>& lvalue(std::array<double,3>&& input) noexcept{++lvalues;return input;}
inline std::array<double,3>&& move(std::array<double,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<double,3>&& const_move(const std::array<double,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<double,3> mutate(std::array<double,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const Mode& read(const Mode& input) noexcept{++reads;return input;}
inline Mode& lvalue(Mode&& input) noexcept{++lvalues;return input;}
inline Mode&& move(Mode&& input) noexcept{++moves;return std::move(input);}
inline const Mode&& const_move(const Mode&& input) noexcept{++const_moves;return std::move(input);}
inline Mode mutate(Mode&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::array<Mode,3>& read(const std::array<Mode,3>& input) noexcept{++reads;return input;}
inline std::array<Mode,3>& lvalue(std::array<Mode,3>&& input) noexcept{++lvalues;return input;}
inline std::array<Mode,3>&& move(std::array<Mode,3>&& input) noexcept{++moves;return std::move(input);}
inline const std::array<Mode,3>&& const_move(const std::array<Mode,3>&& input) noexcept{++const_moves;return std::move(input);}
inline std::array<Mode,3> mutate(std::array<Mode,3>&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const Nested& read(const Nested& input) noexcept{++reads;return input;}
inline Nested& lvalue(Nested&& input) noexcept{++lvalues;return input;}
inline Nested&& move(Nested&& input) noexcept{++moves;return std::move(input);}
inline const Nested&& const_move(const Nested&& input) noexcept{++const_moves;return std::move(input);}
inline Nested mutate(Nested&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const Empty& read(const Empty& input) noexcept{++reads;return input;}
inline Empty& lvalue(Empty&& input) noexcept{++lvalues;return input;}
inline Empty&& move(Empty&& input) noexcept{++moves;return std::move(input);}
inline const Empty&& const_move(const Empty&& input) noexcept{++const_moves;return std::move(input);}
inline Empty mutate(Empty&& input) noexcept{auto out=input;input={};++mutations;return out;}
inline const std::string& text_read(const std::string& input) noexcept{return input;}
inline std::string& text_lvalue(std::string&& input) noexcept{return input;}
inline std::string&& text_move(std::string&& input) noexcept{return std::move(input);}
inline const std::string&& text_const(const std::string&& input) noexcept{return std::move(input);}
inline std::string text_value(std::string&& input) noexcept{return std::move(input);}
inline std::string text_const_value(const std::string&& input) noexcept{return input;}
inline std::string_view text_view(const std::string_view& input) noexcept{return input;}
struct Bridge {static std::string&& text_move(std::string&& input) noexcept{return std::move(input);}};
inline std::string storage;
inline void store(std::string&& input) noexcept{storage=std::move(input);}
inline std::string& global_lvalue() noexcept{return storage;}
inline std::string&& global_move() noexcept{return std::move(storage);}
inline const std::string&& global_const() noexcept{return std::move(std::as_const(storage));}
inline const std::string& global_read() noexcept{return storage;}
inline void clear() noexcept{std::string{}.swap(storage);}
inline std::string_view empty_view() noexcept{return {};}
inline void mutable_input(std::uint64_t&) noexcept{}
inline void volatile_input(volatile std::uint64_t&&) noexcept{}
inline std::uint64_t&& throwing(std::uint64_t&& input){return std::move(input);}
inline std::uint64_t&& deleted(std::uint64_t&&) noexcept=delete;
}
// @koichiro
// @spatial
// @initcheck
