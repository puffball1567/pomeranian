#pragma once
#include <cstdint>
#include <utility>
#include <vector>
namespace native_fixture {
inline std::int64_t live = 0, created = 0, released = 0, moved = 0;
class Counter {
  std::vector<std::int64_t> values;
  bool active = true;
public:
  explicit Counter(std::int64_t n) noexcept : values(4, n) { ++live; ++created; }
  Counter(const Counter&) = delete;
  Counter& operator=(const Counter&) = delete;
  Counter(Counter&& other) noexcept : values(std::move(other.values)), active(std::exchange(other.active, false)) { ++moved; }
  Counter& operator=(Counter&& other) noexcept {
    if (this != &other) {
      ++moved;
      if (active) { --live; ++released; }
      values = std::move(other.values); active = std::exchange(other.active, false);
    }
    return *this;
  }
  ~Counter() noexcept { if (active) { --live; ++released; } }
  std::int64_t read() const noexcept { return values.at(0); }
  void add(std::int64_t n) noexcept { values.at(0) += n; }
  void add(bool n) noexcept { values.at(0) += n ? 1000 : 0; }
};
}
