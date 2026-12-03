#pragma once
#include <cstdint>
namespace void_calls {
void reset(std::uint32_t seed) noexcept;
void record(std::uint32_t a, std::uint32_t b) noexcept;
void record(std::uint64_t a, std::uint64_t b) noexcept;
std::uint32_t mark(std::uint32_t tag) noexcept;
std::uint32_t peek() noexcept;
std::uint32_t trace() noexcept;
std::uint32_t calls() noexcept;
}
