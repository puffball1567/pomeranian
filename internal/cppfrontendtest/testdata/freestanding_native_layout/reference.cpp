// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>

struct Marker {};
struct Cell { std::uint8_t tag; std::uint16_t axes[3]; bool ready; };
struct Frame { std::uint64_t header; Cell grid[2][3]; Marker markers[3]; std::uint32_t tail; };

static_assert(offsetof(Frame, grid[1]) == offsetof(Frame, grid) + 3 * sizeof(Cell));
static_assert(offsetof(Frame, markers[2]) - offsetof(Frame, markers[0]) == 2 * sizeof(Marker));

extern "C" std::int64_t referenceLayout(std::int64_t query) noexcept {
  switch (query) {
    case 0: return sizeof(Frame);
    case 1: return alignof(Frame);
    case 2: return offsetof(Frame, grid[1][2].axes[1]);
    case 3: return offsetof(Frame, markers[2]);
    case 4: return offsetof(Frame, tail);
    case 5: return sizeof(Marker);
    default: return -1;
  }
}
