// @koichiro
#pragma once
#include "native_enums.hpp"
namespace enum_fixture {
inline std::uint64_t flag_operator_calls = 0;
inline U8 operator|(U8,U8) noexcept { ++flag_operator_calls; return U8::Zero; }
inline U8 operator&(U8,U8) noexcept { ++flag_operator_calls; return U8::Zero; }
inline U8 operator^(U8,U8) noexcept { ++flag_operator_calls; return U8::Zero; }
inline U8 operator~(U8) noexcept { ++flag_operator_calls; return U8::Zero; }
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
