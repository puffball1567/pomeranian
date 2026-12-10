#pragma once
// @koichiro file
// @spatial file
// @initcheck file

#include <cstdint>

namespace computed_members {
inline constexpr bool checked_methods = POME_METHOD_NOTHROW == 1;

class Counter {
  std::uint64_t value_;

public:
  explicit Counter(std::uint64_t value) noexcept : value_(value) {}
  void add(std::uint64_t delta) & noexcept(checked_methods) { value_ += delta; }
  std::uint64_t read() const & noexcept(checked_methods) { return value_; }
  std::uint64_t read() & noexcept(checked_methods && sizeof(std::uint64_t) == 8) {
    return value_ + 2;
  }
  std::uint64_t finish() && noexcept(checked_methods) { return 2 * value_; }
  static std::uint64_t marker() noexcept(checked_methods) { return 8; }

  std::uint64_t split() const & noexcept(checked_methods) { return value_; }
  std::uint64_t split() & noexcept(!checked_methods) { return value_; }
};
}
