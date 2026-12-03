#pragma once
#include <cstdint>

namespace foreign_test {
bool mix(bool, bool) noexcept;
std::int8_t mix(std::int8_t, std::int8_t) noexcept;
std::int16_t mix(std::int16_t, std::int16_t) noexcept;
std::int32_t mix(std::int32_t, std::int32_t) noexcept;
std::int64_t mix(std::int64_t, std::int64_t) noexcept;
std::uint8_t mix(std::uint8_t, std::uint8_t) noexcept;
std::uint16_t mix(std::uint16_t, std::uint16_t) noexcept;
std::uint32_t mix(std::uint32_t, std::uint32_t) noexcept;
std::uint64_t mix(std::uint64_t, std::uint64_t) noexcept;
std::uint32_t seed() noexcept;
}
