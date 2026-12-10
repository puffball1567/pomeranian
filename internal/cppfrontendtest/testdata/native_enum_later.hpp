// @koichiro
#pragma once
#include "native_enums.hpp"
inline bool operator==(enum_fixture::U8,enum_fixture::U8) noexcept{return true;}
inline std::uint64_t enum_later_value() noexcept{return 42;}
// @spatial
// @initcheck
// @koichiro
