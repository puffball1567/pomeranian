// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <iostream>

struct Point { std::uint16_t x; std::uint64_t y; float sample; std::uint8_t tags[2]; };
struct Frame { std::uint8_t tag; Point points[3]; Point grid[2][2]; std::uint32_t tail; };

std::uint16_t nextValue() { std::cout << "701\n"; return 11; }
std::int64_t nextPoint() { std::cout << "702\n"; return 1; }
std::uint64_t nextTag() { std::cout << "703\n"; return 1; }
Frame observe(Frame frame) { std::cout << "704\n"; return frame; }
std::int64_t nextRow() { std::cout << "705\n"; return 1; }
std::uint64_t nextColumn() { std::cout << "706\n"; return 0; }

std::uint64_t result() {
  const Frame original{
      .tag = 5,
      .points = {{.x = 2, .y = 3, .sample = 0.5F, .tags = {7}}, {.x = 4, .y = 6}},
      .grid = {{{.y = 19}}, {}},
      .tail = 13};
  Frame changed = original;
  changed.points[static_cast<std::uint64_t>(nextPoint()) % 3].x = nextValue();
  auto& point = changed.points[static_cast<std::uint64_t>(nextPoint()) % 3];
  point.tags[nextTag() % 2] = 17;
  const Point saved = changed.points[1];
  changed.points[static_cast<std::uint64_t>(nextPoint()) % 3] = Point{.x = 23, .y = 29};
  changed.grid[1][0].y = 31;
  changed.grid[0][1] = saved;
  const auto& returned = observe(changed);
  const auto& row = returned.grid[static_cast<std::uint64_t>(nextRow()) % 2];
  const auto read = row[nextColumn() % 2].y;
  if (original.points[1].x != 4 || original.points[1].tags[1] != 0 ||
      original.grid[1][0].y != 0 || changed.grid[1][1].y != 0 ||
      changed.points[0].sample != 0.5F || changed.points[2].x != 0 ||
      changed.points[1].x != 23 || changed.grid[0][1].x != 11) {
    return 0;
  }
  std::cout << sizeof(Frame) << '\n' << alignof(Frame) << '\n' << offsetof(Frame, points) << '\n'
            << offsetof(Frame, grid) << '\n' << offsetof(Frame, tail) << '\n';
  return read + saved.x + saved.tags[1] + changed.points[1].y;
}

int main() { std::cout << result() << '\n'; }
