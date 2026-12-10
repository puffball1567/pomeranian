// @koichiro
#pragma once
#include "nested_arrays.hpp"
namespace const_ref_arrays {
nested_arrays::Matrix change(const nested_arrays::Matrix& input,
                            const std::uint32_t& bias) noexcept;
}
