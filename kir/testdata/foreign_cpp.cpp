#include "foreign_cpp.hpp"

namespace foreign_test {
bool mix(bool a, bool b) noexcept { return a != b; }
std::int8_t mix(std::int8_t a, std::int8_t b) noexcept { return a ^ b; }
std::int16_t mix(std::int16_t a, std::int16_t b) noexcept { return a ^ b; }
std::int32_t mix(std::int32_t a, std::int32_t b) noexcept { return a ^ b; }
std::int64_t mix(std::int64_t a, std::int64_t b) noexcept { return a ^ b; }
std::uint8_t mix(std::uint8_t a, std::uint8_t b) noexcept { return a ^ b; }
std::uint16_t mix(std::uint16_t a, std::uint16_t b) noexcept { return a ^ b; }
std::uint32_t mix(std::uint32_t a, std::uint32_t b) noexcept { return a ^ b; }
std::uint64_t mix(std::uint64_t a, std::uint64_t b) noexcept { return a ^ b; }
std::uint32_t seed() noexcept { return 7; }
}
