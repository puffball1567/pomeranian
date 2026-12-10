#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <utility>
namespace free_ops {
inline std::uint64_t live=0,created=0,released=0,moves=0,ticks=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;ticks=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
inline std::uint64_t tick(std::uint64_t x) noexcept{++ticks;return x;}
inline std::uint64_t tick_count() noexcept{return ticks;}
// @raii
class Number {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Number(std::uint64_t x) noexcept:value(std::make_unique<std::uint64_t>(x)){++live;++created;}
 Number(const Number&)=delete;Number& operator=(const Number&)=delete;
 Number(Number&& n) noexcept:value(std::move(n.value)){++moves;}
 Number& operator=(Number&& n) noexcept{if(this!=&n){if(value){--live;++released;}value=std::move(n.value);++moves;}return *this;}
 ~Number() noexcept{if(value){--live;++released;}}
 std::uint64_t read() const noexcept{return *value;}
 void write(std::uint64_t x) noexcept{*value=x;}
};
// @borrows(a)
// @borrows(b)
inline Number operator+(const Number& a,const Number& b) noexcept{return Number(a.read()+b.read());}
// @borrows(a)
inline std::uint64_t operator+(const Number& a,std::uint64_t b) noexcept{return a.read()+b;}
// @borrows(b)
inline Number operator+(std::uint64_t a,const Number& b) noexcept{return Number(a+b.read());}
// @borrows(a)
inline Number operator-(const Number& a) noexcept{return Number(std::uint64_t(0)-a.read());}
// @borrows(a)
// @borrows(b)
inline bool operator==(const Number& a,const Number& b) noexcept{return (a.read()&255)==(b.read()&255);}
// @borrows(a)
inline bool operator!(const Number& a) noexcept{return a.read()==0;}
// @borrows(a)
inline void operator+=(Number& a,std::uint64_t b) noexcept{a.write(a.read()+b);}
// @moves(a)
// @moves(b)
inline Number operator^(Number a,Number b) noexcept{return Number(a.read()^b.read());}
// @moves(a)
inline Number operator~(Number&& a) noexcept{return std::move(a);}
// @borrows(a)
inline bool operator||(const Number& a,std::uint64_t b) noexcept{return a.read()!=0||b!=0;}
// @borrows(a)
inline std::uint64_t operator/(const Number& a,std::uint64_t b){return a.read()+b;}
std::uint64_t operator*(const Number&,std::uint64_t) noexcept=delete;
}
// @borrows(a)
// @borrows(b)
inline bool operator<(const free_ops::Number& a,const free_ops::Number& b) noexcept{return a.read()<b.read();}
// @spatial
// @initcheck
// @koichiro
