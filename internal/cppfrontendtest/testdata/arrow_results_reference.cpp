// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>

using Transform = std::int64_t (*)(std::int64_t);

std::int64_t twice(std::int64_t value) { return value * 2; }
std::int64_t apply(Transform transform = twice) { return transform(21); }

template <typename T>
T generic(T value) {
  const auto identity = [](T entry) { return entry; };
  return identity(value);
}

void note(std::int64_t value) { std::cout << "void " << value << '\n'; }

int main() {
  const auto add = [](std::int64_t value) { return value + 1; };
  const std::int64_t offset = twice(20);
  const auto with_capture = [offset](std::int64_t value) { return offset + value; };
  const auto defaults = [with_capture](std::int64_t value = 2) { return with_capture(value); };
  std::cout << add(41) << ' ' << with_capture(2) << ' ' << defaults() << ' ' << defaults(3) << ' ' << apply() << '\n';
  std::cout << [](std::int64_t value) { return value * 2; }(21) << '\n';

  struct Message { std::string message; };
  const auto pack = [](const std::string& text) { return Message{text + " with independent storage"}; };
  const auto object = pack("arrow result");
  std::cout << object.message << '\n';

  const std::array<std::int64_t, 2> input{20, 21};
  const auto map = [offset](std::int64_t value) { return offset + value; };
  std::cout << map(input.at(0)) << ' ' << map(input.at(1)) << '\n';

  const auto make = [] { return &twice; };
  const auto balance = [](double value) { return value + 0.25; };
  std::cout << make()(21) << ' ' << balance(41.75) << ' ' << +generic(std::uint8_t{42}) << '\n';

  const auto count = [](auto... values) { return sizeof...(values); };
  std::cout << count(12, 13) << ' ' << count() << '\n';

  const auto effect = [](std::int64_t value) { return static_cast<bool>(std::cout << "value " << value << '\n'); };
  const auto ignore = [](std::int64_t value = 42) { note(value); };
  if (effect(42)) ignore();
}

// @spatial
// @initcheck
