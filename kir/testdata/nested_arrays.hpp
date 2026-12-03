#pragma once
#include <array>
#include <cstdint>
namespace nested_arrays {
using Matrix = std::array<std::array<std::uint32_t, 3>, 2>;
Matrix make(std::uint32_t seed) noexcept;
Matrix change(Matrix value, std::uint32_t bias) noexcept;
}
