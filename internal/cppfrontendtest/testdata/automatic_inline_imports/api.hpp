// @koichiro file
// @spatial file
// @initcheck file
#pragma once
#include <cstdint>

namespace vendor {
inline namespace v2 {
using Word = std::int64_t;
inline Word mix(Word x, Word y) noexcept { return x * 2 + y; }
inline double choose(double x) noexcept { return x + 1.0; }
inline Word clash(Word x) noexcept { return x + 2; }
inline namespace patch {
inline bool enabled(bool x) noexcept { return x; }
}
}

inline std::int64_t choose(std::int64_t x) noexcept { return x + 3; }
inline std::int64_t clash(std::int64_t x) noexcept { return x + 4; }
namespace archive {
inline std::int64_t retired() noexcept { return 5; }
}
}

namespace vendor {
inline namespace v2 {
namespace math {
inline Word delta(Word x) noexcept { return x + 5; }
}
}
}
