#pragma once
#include <cstdint>
#include <cstdio>
#include <cstdlib>

namespace run_io {
inline std::int64_t character() noexcept {
  const int value = std::getchar();
  std::fputs("character read\n", stderr);
  return static_cast<std::int64_t>(value);
}

inline std::int64_t exit_seven() noexcept {
  std::exit(7);
}
}
// @koichiro
// @spatial
// @initcheck
