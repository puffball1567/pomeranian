// @koichiro file
// @spatial file
// @initcheck file

#define POME_CONVERSION_NOTHROW 1
#include "api.hpp"
#include <cstdio>
#include <utility>

int main() {
  using computed_conversion::ScoreAlias;
  using computed_conversion::Word;
  ScoreAlias score(7);
  const auto original = static_cast<Word>(std::as_const(score));
  const auto current = static_cast<Word>(score);
  const auto present = static_cast<bool>(std::as_const(score));
  const auto doubled = static_cast<Word>(std::move(score));
  const auto adjusted = computed_conversion::adjust(current);
  if (original != 7 || current != 8 || !present || doubled != 16 || adjusted != 10) {
    return 1;
  }
  std::printf("%llu\n", static_cast<unsigned long long>(
      original + current + doubled + adjusted + (present ? 1 : 0)));
}
