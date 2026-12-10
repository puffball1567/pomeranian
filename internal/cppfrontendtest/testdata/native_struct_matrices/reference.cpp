// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <iostream>

struct Block {
  std::uint8_t kind;
  std::uint16_t grid[2][3];
  bool flags[2][2][2];
  std::uint32_t tail;
};

std::uint16_t writeValue() { std::cout << "601\n"; return 31; }
std::int64_t writeRow() { std::cout << "602\n"; return 1; }
std::uint64_t writeColumn() { std::cout << "603\n"; return 2; }
Block observe(Block block) { std::cout << "604\n"; return block; }
std::int64_t readRow() { std::cout << "605\n"; return 1; }
std::int64_t readColumn() { std::cout << "606\n"; return 2; }

Block update(Block block) {
  const auto value = writeValue();
  auto& row = block.grid[static_cast<std::uint64_t>(writeRow()) % 2];
  row[writeColumn() % 3] = value;
  block.flags[1][0][1] = true;
  return block;
}

std::uint64_t result() {
  const Block initial{.kind = 9, .grid = {{1, 3}, {5}}, .flags = {{{true}, {false, true}}, {}}, .tail = 17};
  const Block empty{};
  Block changed = update(initial);
  changed.grid[0][1] = 7;
  const auto& returned = observe(changed);
  const auto& row = returned.grid[static_cast<std::uint64_t>(readRow()) % 2];
  const auto value = row[static_cast<std::uint64_t>(readColumn()) % 3];
  if (empty.flags[1][1][1] || empty.grid[1][2] != 0 ||
      initial.grid[0][1] != 3 || initial.grid[1][2] != 0 ||
      initial.flags[1][0][1] || !changed.flags[0][0][0] || !changed.flags[0][1][1] || !changed.flags[1][0][1]) {
    return 0;
  }
  std::cout << sizeof(Block) << '\n' << alignof(Block) << '\n' << offsetof(Block, grid) << '\n'
            << offsetof(Block, flags) << '\n' << offsetof(Block, tail) << '\n';
  return value + changed.grid[0][1] + changed.kind + changed.tail;
}

int main() { std::cout << result() << '\n'; }
