// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <iostream>

struct Cell { std::uint8_t tag; std::uint16_t axes[3]; std::uint64_t total; };
struct Frame { std::uint8_t magic; Cell cells[2][3]; std::uint32_t trailer; };
struct Envelope { std::uint64_t version; Frame body; };

static_assert(offsetof(Frame, cells[1]) == offsetof(Frame, cells) + 3 * sizeof(Cell));
static_assert(offsetof(Frame, cells[1][2].axes[1]) ==
              offsetof(Frame, cells) + 5 * sizeof(Cell) + offsetof(Cell, axes[1]));

int main() {
  std::cout << offsetof(Frame, cells[0][0]) << '\n'
            << offsetof(Frame, cells[1]) << '\n'
            << offsetof(Frame, cells[0][1].total) << '\n'
            << offsetof(Envelope, body.cells[1][2].axes[2]) << '\n'
            << offsetof(Envelope, body.cells[1][2].axes[2]) << '\n';
}
