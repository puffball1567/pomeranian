#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <type_traits>
#include <utility>
namespace native_operators {
inline std::uint64_t live=0,created=0,released=0,moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
// @raii
class Number {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Number(std::uint64_t x) noexcept:value(std::make_unique<std::uint64_t>(x)){++live;++created;}
 Number(const Number&)=delete;Number& operator=(const Number&)=delete;
 Number(Number&& other) noexcept:value(std::move(other.value)){++moves;}
 Number& operator=(Number&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);++moves;}return *this;}
 ~Number() noexcept{if(value){--live;++released;}}
 std::uint64_t read() const & noexcept{return *value;}
 // @borrows(other)
 Number operator+(const Number& other) const & noexcept{return Number(*value+*other.value);}
 std::uint64_t operator+(std::uint64_t x) const & noexcept{return *value+x;}
 Number operator-() const & noexcept{return Number(std::uint64_t(0)-*value);}
 // @borrows(other)
 bool operator==(const Number& other) const & noexcept{return *value==*other.value;}
 explicit operator bool() const & noexcept{return *value!=0;}
 std::uint64_t operator()(std::uint64_t x) const & noexcept{return *value+x;}
 template<class T> T operator()(T a,T b) const & noexcept{static_assert(std::is_same_v<T,std::uint64_t>);return *value+a+b;}
 std::uint64_t operator[](std::uint64_t x) const & noexcept{return *value^(x*17);}
 void operator+=(std::uint64_t x) & noexcept{*value+=x;}
 void operator++() & noexcept{++*value;}
 std::uint64_t operator++(int) & noexcept{const auto old=*value;++*value;return old;}
 std::uint64_t operator~() const && noexcept{return ~*value;}
 std::uint64_t operator!() const & {return *value;}
 std::uint64_t operator*(std::uint64_t) const & noexcept=delete;
private:
 std::uint64_t operator/(std::uint64_t x) const & noexcept{return x;}
};
}
// @spatial
// @initcheck
// @koichiro
