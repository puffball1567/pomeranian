#pragma once
// @koichiro
#include <cstdint>
namespace example {
class Counter {
 std::uint64_t value;
public:
 explicit Counter(std::uint64_t initial) noexcept:value(initial){}
 std::uint64_t read() const & noexcept{return value;}
 void add(std::uint64_t amount) & noexcept{value+=amount;}
 std::uint64_t finish() && noexcept{return value;}
 std::uint64_t finish() const && noexcept{return value;}
};
}
// @spatial
// @initcheck
// @koichiro
