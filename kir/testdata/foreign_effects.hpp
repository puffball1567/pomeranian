#pragma once
#include <cstdint>
namespace foreign_effects {
std::uint32_t reset(std::uint32_t seed) noexcept;
std::uint32_t step(std::uint32_t tag) noexcept;
bool predicate(std::uint32_t tag) noexcept;
std::uint32_t combine(std::uint32_t a, std::uint32_t b) noexcept;
std::uint32_t peek() noexcept;
std::uint32_t trace_value() noexcept;
std::uint32_t calls_value() noexcept;
}
