// @koichiro
#include "out_mixed.hpp"
#define KIR_MIXED_INSTANTIATE(T) \
 template void out_mixed::plain<T>(T, std::int32_t, std::uint16_t*, std::size_t, std::uint32_t*, T*, std::size_t) noexcept; \
 template std::int32_t out_mixed::status<T>(T, std::int32_t, std::uint16_t*, std::size_t, std::uint32_t*, T*, std::size_t) noexcept; \
 template void out_mixed::ref_plain<T>(T, std::int32_t, std::uint16_t*, std::size_t, std::uint32_t&, T*, std::size_t) noexcept; \
 template std::int32_t out_mixed::ref_status<T>(T, std::int32_t, std::uint16_t*, std::size_t, std::uint32_t&, T*, std::size_t) noexcept;
KIR_MIXED_INSTANTIATE(std::int8_t)
KIR_MIXED_INSTANTIATE(std::int16_t)
KIR_MIXED_INSTANTIATE(std::int32_t)
KIR_MIXED_INSTANTIATE(std::int64_t)
KIR_MIXED_INSTANTIATE(std::uint8_t)
KIR_MIXED_INSTANTIATE(std::uint16_t)
KIR_MIXED_INSTANTIATE(std::uint32_t)
KIR_MIXED_INSTANTIATE(std::uint64_t)
#undef KIR_MIXED_INSTANTIATE
