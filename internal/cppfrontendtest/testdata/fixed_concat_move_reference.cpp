// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>

using I64 = std::int64_t;

std::array<std::string, 1> part(I64 value) {
  std::cout << "part " << value << '\n';
  return {"produced-012345678901234567890-" + std::to_string(value)};
}

std::array<std::string, 0> empty_part(I64 value) {
  std::cout << "empty " << value << '\n';
  return {};
}

int main() {
  const std::array<std::string, 2> saved{
      "saved-first-012345678901234567890", "saved-second-012345678901234567890"};
  const auto first = part(1);
  const auto second = part(2);
  const std::array<std::string, 4> joined{saved.at(0), saved.at(1), first.at(0), second.at(0)};
  std::cout << joined.size();
  for (const auto& value : joined) std::cout << ' ' << value;
  std::cout << ' ' << saved.at(0) << '\n';

  std::array<std::string, 4> copied{saved.at(0), saved.at(1), saved.at(0), saved.at(1)};
  copied.at(0) = "replacement";
  std::cout << copied.size() << ' ' << copied.at(0) << ' ' << copied.at(2)
            << ' ' << saved.at(0) << '\n';

  static_cast<void>(empty_part(3));
  const auto singleton = part(4);
  std::cout << singleton.size() << ' ' << singleton.at(0) << '\n';
}
