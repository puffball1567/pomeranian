// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

using I64 = std::int64_t;
using Row = std::array<std::string, 2>;

Row row(I64 value) {
  return {"first-012345678901234567890-" + std::to_string(value),
          "second-012345678901234567890-" + std::to_string(value)};
}

std::array<Row, 1> tile(I64 value) {
  std::cout << "tile " << value << '\n';
  return {row(value)};
}

std::array<Row, 0> empty_tile(I64 value) {
  std::cout << "empty " << value << '\n';
  return {};
}

std::vector<Row> owning_rows(I64 value) {
  std::cout << "owning " << value << '\n';
  return {row(value)};
}

std::array<std::array<Row, 1>, 1> volume(I64 value) {
  std::cout << "volume " << value << '\n';
  return {std::array<Row, 1>{row(value)}};
}

int main() {
  const auto base = tile(0);
  const auto first = tile(1);
  const auto second = tile(2);
  const std::array<Row, 3> joined{base.at(0), first.at(0), second.at(0)};
  std::cout << joined.size() << ' ' << joined.at(0).at(0) << ' ' << joined.at(1).at(1)
            << ' ' << joined.at(2).at(0) << ' ' << base.at(0).at(0) << '\n';

  static_cast<void>(empty_tile(3));
  const auto flat_source = tile(4);
  const Row flattened = flat_source.at(0);
  std::cout << flattened.size() << ' ' << flattened.at(0) << ' ' << flattened.at(1) << '\n';

  const auto mixed_source = owning_rows(5);
  std::vector<std::string> mixed;
  for (const auto& item : mixed_source) mixed.insert(mixed.end(), item.begin(), item.end());
  std::cout << mixed.size() << ' ' << mixed.at(0) << ' ' << mixed.at(1) << '\n';

  const auto deep_source = volume(6);
  const Row deep = deep_source.at(0).at(0);
  std::cout << deep.size() << ' ' << deep.at(0) << ' ' << deep.at(1) << '\n';

  Row copied = base.at(0);
  copied.at(0) = "replacement";
  std::cout << copied.at(0) << ' ' << copied.at(1) << ' ' << base.at(0).at(0) << '\n';
}
