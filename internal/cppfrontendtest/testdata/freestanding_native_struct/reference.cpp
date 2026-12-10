// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iterator>

struct Cell { std::uint8_t reading; bool valid; };
struct Frame { Cell grid[2][2]; std::uint16_t bias; std::uint8_t bytes[48]; };

static Frame adjust(Frame frame, std::int64_t row, std::uint64_t column, std::uint8_t reading) noexcept {
  auto& cells = frame.grid[static_cast<std::uint64_t>(row) % 2];
  auto& cell = cells[column % 2];
  cell.reading += reading;
  cell.valid = true;
  return frame;
}

static std::uint8_t temporaryReading(Frame frame, std::int64_t row, std::uint64_t column) noexcept {
  const auto& adjusted = adjust(frame, row, column, 19);
  const auto& cells = adjusted.grid[static_cast<std::uint64_t>(row) % 2];
  return cells[column % 2].reading;
}

extern "C" std::uint64_t referenceStruct() noexcept {
  const Frame original{.grid = {{{3, true}}, {{7, false}}}, .bias = 5, .bytes = {31}};
  const auto row = static_cast<std::int64_t>(original.bias) % 2;
  Frame updated = adjust(original, row, 1, 11);
  const Cell saved = updated.grid[1][1];
  updated.grid[1][1] = Cell{13, false};
  updated.grid[0][1] = saved;
  updated.bytes[47] += 17;
  Frame copy{};
  copy = updated;
  updated.grid[0][0].reading += 20;
  updated.bytes[0] -= 31;
  const auto& copiedRow = copy.grid[static_cast<std::uint64_t>(row) % 2];
  if (original.grid[1][1].valid || original.grid[1][1].reading != 0 ||
      copy.grid[1][1].valid || !copy.grid[0][1].valid || !copy.grid[0][0].valid ||
      original.bytes[47] != 0 || copy.bytes[47] != 17 || copy.bytes[0] != 31 ||
      std::size(copy.grid) != 2 || std::size(copiedRow) != 2 || std::size(copy.bytes) != 48) return 0;
  return static_cast<std::uint64_t>(copy.grid[1][1].reading) + copy.grid[0][1].reading +
    temporaryReading(original, 0, 1) + copy.grid[0][0].reading + original.grid[1][0].reading + copy.bias;
}
