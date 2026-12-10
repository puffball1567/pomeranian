// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iterator>

struct Cell {
  std::uint16_t reading;
  std::uint8_t flags[2];
};
struct Row { Cell cells[2]; };
struct Grid { Row rows[2]; };

static Grid adjust(Grid grid, std::int64_t row, std::uint64_t column, std::uint16_t extra) noexcept {
  auto& cells = grid.rows[static_cast<std::uint64_t>(row) % 2].cells;
  auto& cell = cells[column % 2];
  cell = Cell{static_cast<std::uint16_t>(cell.reading + extra), {cell.flags[0], 9}};
  return grid;
}

static std::uint64_t sample(Grid grid, std::int64_t row, std::uint64_t column) noexcept {
  const auto adjusted = adjust(grid, row, column, 17);
  const auto& cells = adjusted.rows[static_cast<std::uint64_t>(row) % 2].cells;
  const auto cell = cells[column % 2];
  return static_cast<std::uint64_t>(cell.reading) + cell.flags[1];
}

extern "C" std::uint64_t referenceArray() noexcept {
  const Grid original{{Row{{Cell{3, {1}}, Cell{5, {}}}},
                       Row{{Cell{7, {2}}, Cell{11, {3}}}}}};
  auto copy = adjust(original, 1, 0, 19);
  copy.rows[0] = copy.rows[1];
  if (original.rows[1].cells[0].reading != 7 || original.rows[1].cells[0].flags[1] != 0 ||
      copy.rows[0].cells[0].flags[0] != 2 || copy.rows[0].cells[1].reading != 11) {
    return 0;
  }
  return static_cast<std::uint64_t>(copy.rows[0].cells[0].reading) + copy.rows[0].cells[0].flags[1] +
      sample(original, 0, 1) + std::size(copy.rows) + std::size(copy.rows[1].cells);
}
