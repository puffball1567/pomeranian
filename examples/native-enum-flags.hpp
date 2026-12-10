// @koichiro
#pragma once
#include <cstdint>
namespace flags_example {
enum class Access : std::uint8_t { None=0, Read=1, Write=2, Execute=4 };
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
