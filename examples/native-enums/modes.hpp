// @koichiro
#pragma once
#include <cstdint>

namespace app {
enum class Mode : std::uint8_t { Idle = 0, Ready = 42 };
inline Mode echo(Mode value) noexcept { return value; }
}
// @spatial
// @initcheck
// @koichiro
