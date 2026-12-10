// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

struct Label {
  std::uint16_t code;
  bool active;
};

U8 seed() {
  std::cout << "seed\n";
  return 0;
}

I64 visit(const char* label, I64 value) {
  std::cout << label << ' ' << value << '\n';
  return value;
}

int main() {
  const std::array<I64, 3> fixed{1, 2, 3};
  std::array<U8, 3> mapped{};
  std::array<Label, 3> records{};
  for (std::size_t i = 0; i < fixed.size(); ++i) {
    mapped.at(i) = fixed.at(i) == 2 ? 42 : 7;
    records.at(i) = Label{500, fixed.at(i) == 2};
  }
  std::cout << +mapped.at(0) << ' ' << +mapped.at(1) << ' ' << +mapped.at(2) << ' '
            << records.at(1).code << ' ' << std::boolalpha << records.at(1).active << '\n';

  const std::vector<I64> values{40, 41};
  const std::string text = "capture with independent string storage";
  std::vector<std::string> messages;
  std::vector<U8> narrow;
  for (std::size_t i = 0; i < values.size(); ++i) {
    messages.push_back(values.at(i) == 40 ? text : "last");
    narrow.push_back(i == 0 ? 42 : 43);
  }
  std::cout << messages.at(0) << ' ' << messages.at(1) << ' '
            << +narrow.at(0) << ' ' << +narrow.at(1) << '\n';

  auto left = seed();
  for (std::size_t i = 0; i < fixed.size(); ++i) {
    visit("left", static_cast<I64>(i));
    left = fixed.at(i) == 3 ? 42 : 7;
  }
  U8 right = 0;
  for (std::size_t i = values.size(); i > 0; --i) {
    visit("right", static_cast<I64>(i - 1));
    right = values.at(i - 1) == 40 ? 43 : 44;
  }
  for (const auto value : fixed) visit("fixed", value);
  for (const auto value : values) visit("dynamic", value);

  const std::array<std::unique_ptr<U8>, 2> owners{std::make_unique<U8>(40), std::make_unique<U8>(41)};
  std::vector<U8> before;
  for (const auto& owner : owners) before.push_back(*owner == 40 ? 8 : 9);
  for (const auto& owner : owners) *owner = *owner > 40 ? 42 : 41;
  U8 folded = 0;
  for (const auto& owner : owners) folded = *owner > 41 ? *owner : 7;
  for (const auto& owner : owners) visit("box", *owner);
  std::cout << +left << ' ' << +right << ' ' << +before.at(0) << ' ' << +before.at(1) << ' '
            << owners.size() << ' ' << +folded << '\n';
}
