// @koichiro
#include "out_status.hpp"
#define KIR_STATUS_INSTANTIATE(T) \
 template std::int32_t out_status::value<T>(T, std::int32_t, T*) noexcept; \
 template std::int32_t out_status::buffer<T>(T, std::int32_t, T*, std::size_t) noexcept; \
 template T out_status::code<T>(T, std::uint64_t*) noexcept;
KIR_STATUS_INSTANTIATE(std::int8_t)
KIR_STATUS_INSTANTIATE(std::int16_t)
KIR_STATUS_INSTANTIATE(std::int32_t)
KIR_STATUS_INSTANTIATE(std::int64_t)
KIR_STATUS_INSTANTIATE(std::uint8_t)
KIR_STATUS_INSTANTIATE(std::uint16_t)
KIR_STATUS_INSTANTIATE(std::uint32_t)
KIR_STATUS_INSTANTIATE(std::uint64_t)
#undef KIR_STATUS_INSTANTIATE
