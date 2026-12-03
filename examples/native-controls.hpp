#pragma once
#include <cstdint>
namespace native_control_example {
class Counter {
  std::int64_t value;
public:
  explicit Counter(std::int64_t n) noexcept : value(n) {}
  Counter(const Counter&) = delete;
  Counter& operator=(const Counter&) = delete;
  Counter(Counter&&) noexcept = default;
  Counter& operator=(Counter&&) noexcept = default;
  ~Counter() noexcept = default;
  std::int64_t read() const noexcept { return value; }
};
}
