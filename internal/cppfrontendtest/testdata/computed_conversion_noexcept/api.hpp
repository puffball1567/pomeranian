#pragma once
// @koichiro file
// @spatial file
// @initcheck file

#include <cstdint>

namespace computed_conversion {
using Word = std::uint64_t;
inline constexpr bool checked = POME_CONVERSION_NOTHROW == 1;

class Score {
  Word value_;

public:
  explicit Score(Word value) noexcept : value_(value) {}

  explicit operator Word() const & noexcept([]() -> bool { return checked; }()) {
    return value_;
  }
  explicit operator Word() & noexcept(checked) { return ++value_; }
  explicit operator Word() && noexcept(checked) { return 2 * value_; }

  explicit operator bool() const & noexcept(checked) { return value_ != 0; }
  explicit operator bool() & noexcept(!checked) { return value_ != 0; }
};
using ScoreAlias = Score;

inline auto adjust(Word value) noexcept([]() -> bool { return checked; }()) -> Word {
  return value + 2;
}
}
