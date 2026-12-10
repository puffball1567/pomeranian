// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <limits>

struct Cell { std::uint32_t count; float rate; };
struct Frame { Cell grid[2][2]; std::uint16_t samples[3]; std::int16_t signed_value; std::uint64_t total; };

std::uint32_t amount() { std::cout << "801\n"; return 5; }
std::int64_t row() { std::cout << "802\n"; return 1; }
std::uint64_t column() { std::cout << "803\n"; return 0; }
std::uint16_t increment() { std::cout << "804\n"; return 4; }
std::int64_t slot() { std::cout << "805\n"; return 1; }

int main() {
  Frame frame{.grid = {{}, {{.count = 12, .rate = 4.0f}}}, .samples = {3, 9, 14}, .signed_value = -19, .total = 0};
  const auto increase = amount();
  auto& selected = frame.grid[static_cast<std::uint64_t>(row()) % 2];
  selected[column() % 2].count += increase;
  ++frame.grid[1][0].count;
  frame.grid[1][0].count--;
  frame.grid[1][0].count -= 2;
  frame.grid[1][0].count *= 3;
  frame.grid[1][0].count /= 5;
  frame.grid[1][0].count %= 4;
  frame.grid[1][0].count &= 7;
  frame.grid[1][0].count |= 8;
  frame.grid[1][0].count ^= 2;
  frame.grid[1][0].count <<= std::uint8_t{2};
  frame.grid[1][0].count >>= 1;
  frame.samples[static_cast<std::uint64_t>(slot()) % 3] += increment();
  frame.samples[2] ^= 3;
  frame.grid[1][0].rate *= 2.0f;
  frame.grid[1][0].rate /= 4.0f;
  frame.grid[1][0].rate += 1.5f;
  frame.grid[1][0].rate -= 0.5f;
  frame.signed_value %= 5;
  frame.signed_value >>= 1;
  frame.total = std::numeric_limits<std::uint64_t>::max();
  frame.total++;
  frame.total += 17;
  const std::uint64_t rate = frame.grid[1][0].rate == 3.0f ? 3 : 0;
  std::cout << frame.grid[1][0].count << '\n' << frame.samples[1] << '\n' << frame.samples[2] << '\n'
            << frame.grid[1][0].rate << '\n' << frame.signed_value << '\n' << frame.total << '\n';
  std::cout << frame.grid[1][0].count + frame.samples[1] + frame.samples[2] + rate + frame.total << '\n';
}
