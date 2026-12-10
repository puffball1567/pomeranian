#pragma once
// @koichiro
#include "native_counter.hpp"
namespace native_control {
inline std::int64_t Live() noexcept { return native_fixture::live; }
inline std::int64_t Created() noexcept { return native_fixture::created; }
inline std::int64_t Released() noexcept { return native_fixture::released; }
}
// @koichiro
