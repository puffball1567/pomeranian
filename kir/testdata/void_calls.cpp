#include "void_calls.hpp"
namespace void_calls {
static std::uint32_t state=0, tags=0, count=0;
void reset(std::uint32_t seed) noexcept { state=seed; tags=0; count=0; }
void record(std::uint32_t a,std::uint32_t b) noexcept {
  state=(state*33+a)^b; tags=(tags*17+a)*17+b; ++count;
}
void record(std::uint64_t,std::uint64_t) noexcept { record(std::uint32_t(999),std::uint32_t(999)); }
std::uint32_t mark(std::uint32_t tag) noexcept { record(tag,std::uint32_t(1)); return state; }
std::uint32_t peek() noexcept { return state; }
std::uint32_t trace() noexcept { return tags; }
std::uint32_t calls() noexcept { return count; }
}
