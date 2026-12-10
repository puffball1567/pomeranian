// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>

struct Point {
  std::uint16_t x;
  std::uint8_t tags[2];
};

using Row = std::array<Point, 2>;
using Grid = std::array<Row, 2>;

Point replacement() { std::cout << "101\n"; return {20, {2, 5}}; }
std::size_t row() { std::cout << "102\n"; return 1; }
std::size_t column() { std::cout << "103\n"; return 0; }
std::uint16_t increment() { std::cout << "104\n"; return 7; }
std::size_t tag_index() { std::cout << "105\n"; return 1; }
Grid observe(Grid grid) { std::cout << "106\n"; return grid; }

Grid edit(Grid grid) {
  grid.at(row()).at(column()) = replacement();
  grid.at(row()).at(column()).x += increment();
  auto& point = grid.at(row()).at(column());
  const auto tag = tag_index();
  if (tag < 2) point.tags[tag]++;
  return grid;
}

std::uint64_t result() {
  const Grid original{{Row{{Point{3, {}}, Point{5, {}}}},
                       Row{{Point{7, {}}, Point{11, {}}}}}};
  auto changed = edit(original);
  const auto read = observe(changed).at(row()).at(column());
  const auto width = observe(changed).at(row()).size();
  changed[0] = changed[1];
  const std::array<Point, 0> empty{};
  if (original[1][0].x != 7 || original[1][0].tags[1] != 0 ||
      changed[0][0].x != 27 || changed[0][0].tags[1] != 6 ||
      changed[0][1].x != 11 || read.x != 27) {
    return 0;
  }
  return changed.size() + width + empty.size() + read.x + read.tags[1];
}

int main() {
  const auto value = result();
  std::cout << value << '\n';
}
