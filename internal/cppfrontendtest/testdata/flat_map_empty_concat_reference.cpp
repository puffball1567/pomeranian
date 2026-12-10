// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using I64 = std::int64_t;

bool choose(I64 value) {
  std::cout << "choose " << value << '\n';
  return value == 0;
}

std::array<std::string, 1> finish(I64 value) {
  std::cout << "finish " << value << '\n';
  return {"done"};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  std::vector<I64> digits;
  for (const auto value : input) {
    static_cast<void>(choose(value));
    digits.push_back(4);
  }
  std::cout << digits.size() << ' ' << digits.at(0) << ' ' << digits.at(1) << '\n';

  std::vector<std::string> words;
  std::vector<I64> wrapped;
  for ([[maybe_unused]] const auto value : input) {
    words.insert(words.end(), {"ready", "!"});
    wrapped.push_back(7);
  }
  std::cout << words.size() << ' ' << words.at(0) << ' ' << words.at(1) << ' '
            << words.at(3) << '\n';
  std::cout << wrapped.size() << ' ' << wrapped.at(0) << ' ' << wrapped.at(1) << '\n';

  const std::array<std::unique_ptr<I64>, 2> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1)
  };
  std::vector<bool> boxed;
  for (const auto& owner : boxes)
    if (!choose(*owner)) boxed.push_back(true);
  I64 total = 0;
  for (const auto& owner : boxes) total += *owner;
  std::cout << std::boolalpha << boxed.size() << ' ' << boxed.at(0) << ' ' << total << '\n';

  std::vector<std::string> texts;
  for (const auto value : input) {
    if (value == 0) continue;
    const auto part = finish(value);
    texts.insert(texts.end(), part.begin(), part.end());
  }
  std::cout << texts.size() << ' ' << texts.at(0) << '\n';
}
