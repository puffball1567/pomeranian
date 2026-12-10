#pragma once
// @koichiro
#include <cstdint>
namespace operator_effects {
inline std::uint64_t calls=0,trace=0;
inline void reset() noexcept{calls=0;trace=0;}
inline std::uint64_t next(std::uint64_t value,std::uint64_t tag) noexcept{++calls;trace=trace*131+tag;return value;}
inline std::uint64_t count() noexcept{return calls;}
inline std::uint64_t events() noexcept{return trace;}
}
// @koichiro
// @spatial
// @initcheck
