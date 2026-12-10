// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;
using ByteStep = U8 (*)(U8);
using Words = std::vector<std::string> (*)(I64);

struct Info {
  std::uint16_t code;
  bool ready;
};

template <typename T>
T apply(T value, T (*callback)(T)) { return callback(value); }

Words factory() {
  return [](I64 count) -> std::vector<std::string> {
    if (count == 0) return {};
    return {"factory result with independent storage"};
  };
}

std::size_t from_default(Words callback = [](I64) -> std::vector<std::string> { return {}; }) {
  return callback(0).size();
}

I64 effect(I64 value) {
  std::cout << "effect " << value << '\n';
  return value;
}

int main() {
  const ByteStep next = [](U8 value) -> U8 { return value == 0 ? 42 : 7; };
  const std::array<ByteStep, 2> paired{
    [](U8) -> U8 { return 12; }, [](U8) -> U8 { return 13; }
  };
  std::cout << +next(0) << ' ' << +next(1) << ' ' << +paired.at(0)(0) << ' '
            << +paired.at(1)(1) << ' ' << +apply(U8{41}, +[](U8) -> U8 { return 42; }) << '\n';

  const std::string label = "captured string with independent storage";
  const auto collect = [&label](I64 count) -> std::vector<std::string> {
    if (count == 0) return {};
    return {label};
  };
  const auto alias = collect;
  const auto captured = alias(1);
  const auto created = factory()(1);
  std::cout << captured.at(0) << ' ' << collect(0).size() << '\n';
  std::cout << created.at(0) << ' ' << factory()(0).size() << ' ' << from_default() << ' '
            << from_default([](I64) -> std::vector<std::string> { return {"override"}; }) << '\n';

  const auto info = []() -> Info { return {500, true}; };
  const auto report = [](I64 value) { effect(value); };
  std::cout << info().code << ' ' << std::boolalpha << info().ready << '\n';
  report(42);
}
