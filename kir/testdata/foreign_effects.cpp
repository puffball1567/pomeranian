#include "foreign_effects.hpp"
namespace foreign_effects {
static std::uint32_t state, trace, calls;
std::uint32_t reset(std::uint32_t seed) noexcept {
  state = seed; trace = 0; calls = 0; return state;
}
std::uint32_t step(std::uint32_t tag) noexcept {
  state = state * 1664525u + 1013904223u + tag;
  trace = trace * 33u + tag;
  ++calls;
  return state;
}
bool predicate(std::uint32_t tag) noexcept { return (step(tag) & 1u) != 0; }
std::uint32_t combine(std::uint32_t a, std::uint32_t b) noexcept { return (a * 33u) ^ b; }
std::uint32_t peek() noexcept { return state; }
std::uint32_t trace_value() noexcept { return trace; }
std::uint32_t calls_value() noexcept { return calls; }
}
