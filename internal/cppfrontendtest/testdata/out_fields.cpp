// @koichiro
#include "out_fields.hpp"
#define KIR_FIELDS_INSTANTIATE(T) \
 template void out_fields::fields<T>(T, std::int32_t, T*, std::uint64_t*) noexcept; \
 template std::int32_t out_fields::status<T>(T, std::int32_t, T*, std::uint64_t*) noexcept;
KIR_FIELDS_INSTANTIATE(std::int8_t)
KIR_FIELDS_INSTANTIATE(std::int16_t)
KIR_FIELDS_INSTANTIATE(std::int32_t)
KIR_FIELDS_INSTANTIATE(std::int64_t)
KIR_FIELDS_INSTANTIATE(std::uint8_t)
KIR_FIELDS_INSTANTIATE(std::uint16_t)
KIR_FIELDS_INSTANTIATE(std::uint32_t)
KIR_FIELDS_INSTANTIATE(std::uint64_t)
#undef KIR_FIELDS_INSTANTIATE
