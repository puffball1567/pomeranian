// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using I64 = std::int64_t;
constexpr char alpha[] = "alpha payload with independent storage";
constexpr char beta[] = "beta payload with independent storage";
constexpr char gamma[] = "gamma payload with independent storage";
constexpr char delta[] = "delta payload with independent storage";

std::vector<std::string> expand(I64 value, I64 index) {
  std::cout << "expand " << value << ' ' << index << '\n';
  if (value == 0) return {};
  if (value == 1) return {alpha, beta};
  return {gamma};
}

std::array<std::string, 2> fixed_words(I64 value) {
  if (value == 1) return {alpha, beta};
  return {delta, gamma};
}

int main() {
  const std::array<I64, 3> input{0, 1, 2};
  std::vector<std::string> text, fixed;
  for (std::size_t i = 0; i < input.size(); ++i) {
    const auto chunk = expand(input.at(i), static_cast<I64>(i));
    text.insert(text.end(), chunk.begin(), chunk.end());
  }
  std::cout << text.size() << ' ' << text.at(0) << ' ' << text.at(1) << ' ' << text.at(2) << '\n';
  for (const auto value : std::array<I64, 2>{1, 2}) {
    const auto chunk = fixed_words(value);
    fixed.insert(fixed.end(), chunk.begin(), chunk.end());
  }
  std::cout << fixed.size() << ' ' << fixed.at(0) << ' ' << fixed.at(2) << ' ' << fixed.at(3) << '\n';

  const std::array<std::unique_ptr<I64>, 3> owners{
    std::make_unique<I64>(0), std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  std::vector<std::string> from_owners, owners_fixed;
  I64 sum = 0;
  for (std::size_t i = 0; i < owners.size(); ++i) {
    const auto value = *owners.at(i);
    const auto chunk = expand(value, static_cast<I64>(i));
    from_owners.insert(from_owners.end(), chunk.begin(), chunk.end());
    const auto fixed_chunk = fixed_words(value);
    owners_fixed.insert(owners_fixed.end(), fixed_chunk.begin(), fixed_chunk.end());
    sum += value;
  }
  std::cout << from_owners.size() << ' ' << from_owners.at(0) << ' ' << from_owners.at(2) << ' ' << sum << '\n';
  std::cout << owners_fixed.size() << ' ' << owners_fixed.at(1) << ' ' << owners_fixed.at(2) << '\n';

  const std::vector<std::vector<std::string>> saved{{"retained nested payload with independent storage"}};
  std::vector<std::vector<std::string>> rows;
  for (const auto value : input) {
    if (value != 0) rows.push_back(saved.at(0));
  }
  std::cout << rows.size() << ' ' << rows.at(1).at(0) << ' ' << saved.at(0).at(0) << '\n';

  const std::array<bool, 4> flags{false, true, false, true};
  std::vector<bool> copied_flags, fixed_flags, from_flag_owners;
  for (const auto value : flags) {
    if (value) copied_flags.insert(copied_flags.end(), {true, false});
    fixed_flags.push_back(!value);
  }
  const std::array<std::unique_ptr<bool>, 3> boxed_flags{
    std::make_unique<bool>(false), std::make_unique<bool>(true), std::make_unique<bool>(true)
  };
  for (const auto& value : boxed_flags) {
    if (*value) from_flag_owners.insert(from_flag_owners.end(), {true, false});
  }
  const std::array<bool, 0> no_flags{};
  std::cout << std::boolalpha << copied_flags.size() << ' ' << copied_flags.at(0) << ' ' << copied_flags.at(3) << '\n';
  std::cout << fixed_flags.size() << ' ' << fixed_flags.at(0) << ' ' << fixed_flags.at(1) << '\n';
  std::cout << from_flag_owners.size() << ' ' << from_flag_owners.at(2) << ' ' << from_flag_owners.at(3) << ' ' << no_flags.size() << '\n';
}
