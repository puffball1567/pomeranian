// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <iterator>

struct Cell { std::uint16_t values[4]; std::uint8_t length; };
struct Packet { Cell cells[2][3]; std::uint8_t tags[5]; };
struct Frame { Packet packet; };

Frame observe(Frame frame) { std::cout << "701\n"; return frame; }
std::int64_t row() { std::cout << "702\n"; return 1; }
std::uint64_t column() { std::cout << "703\n"; return 2; }

int main() {
  const Frame frame{.packet = {.cells = {{}, {{}, {}, {.values = {4}, .length = 7}}}, .tags = {}}};
  std::cout << std::size(frame.packet.cells) << '\n';
  const auto& first = observe(frame);
  const auto& selected = first.packet.cells[static_cast<std::uint64_t>(row()) % 2];
  std::cout << std::size(selected) << '\n';
  const auto& second = observe(frame);
  const auto& next = second.packet.cells[static_cast<std::uint64_t>(row()) % 2];
  std::cout << std::size(next[column() % 3].values) << '\n';
  std::cout << std::size(frame.packet.tags) << '\n';
  std::cout << static_cast<std::uint64_t>(frame.packet.cells[1][2].length) << '\n';
  std::cout << std::size(frame.packet.cells) * 100 + std::size(frame.packet.cells[1]) * 10 +
      std::size(frame.packet.cells[1][2].values) << '\n';
}
