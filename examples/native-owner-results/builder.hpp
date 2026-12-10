#pragma once
// @koichiro
#include <cstdint>
namespace example {
class Packet {
 std::uint64_t value;
public:
 explicit Packet(std::uint64_t n) noexcept:value(n){}
 Packet clone() const & noexcept{return Packet(value);}
 std::uint64_t read() const & noexcept{return value;}
};
class Builder {
 std::uint64_t value;
public:
 explicit Builder(std::uint64_t n) noexcept:value(n){}
 void add(std::uint64_t n) & noexcept{value+=n;}
 Packet finish() && noexcept{return Packet(value);}
};
inline Builder make_builder(std::uint64_t n) noexcept{return Builder(n);}
}
// @spatial
// @initcheck
// @koichiro
