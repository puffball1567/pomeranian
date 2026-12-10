// @koichiro
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;
using Step = U8 (*)(U8);

struct Reading {
  std::uint16_t code;
  bool active;
};

bool trace(const char* label, bool value) {
  std::cout << label << '\n';
  return value;
}

std::vector<std::string> assemble(bool flag) {
  const std::string label = "captured string with independent storage";
  return [&label](bool include) -> std::vector<std::string> {
    if (include) return {label};
    return {};
  }(flag);
}

I64 count(const std::vector<std::string>& values) { return static_cast<I64>(values.size()); }

template <typename T>
T identity(T value) { return [](T item) { return item; }(value); }

int main() {
  const auto narrow = [](bool flag) -> U8 {
    if (flag) return 42;
    return 7;
  }(trace("argument", true));
  U8 updated = 0;
  updated = []() -> U8 { return 44; }();
  const auto declared = []() -> U8 { return 45; }();
  const auto fallback = []() -> I64 { return 43; }();
  std::cout << +narrow << ' ' << +updated << ' ' << +declared << ' ' << fallback << ' ' << +identity(U8{46}) << '\n';

  const auto words = assemble(true);
  std::cout << words.at(0) << ' ' << assemble(false).size() << ' '
            << count([]() -> std::vector<std::string> { return {}; }()) << '\n';
  const auto bytes = [](bool head, const std::vector<I64>& tail) -> std::vector<U8> {
    if (head && !tail.empty()) return {41, 42};
    return {};
  }(true, {5});
  const auto reading = []() -> Reading { return {500, true}; }();
  std::cout << +bytes.at(1) << ' ' << reading.code << ' ' << std::boolalpha << reading.active << '\n';

  const auto step = []() -> Step { return [](U8 value) -> U8 { return static_cast<U8>(value + 1); }; }();
  std::cout << +step(255) << '\n';
  [](bool value) { return trace("optional", value); }(true);
}
