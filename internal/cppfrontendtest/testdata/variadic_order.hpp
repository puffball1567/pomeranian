#pragma once
#include <cstdint>

namespace variadic_order {
inline std::int64_t trace_value = 0;
inline std::int64_t call_count = 0;
inline std::int64_t mark(std::int64_t value) noexcept {
  trace_value = trace_value * 10 + value;
  ++call_count;
  return value;
}
inline std::int64_t trace() noexcept { return trace_value; }
inline std::int64_t calls() noexcept { return call_count; }
}
