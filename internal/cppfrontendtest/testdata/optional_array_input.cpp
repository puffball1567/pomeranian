// @koichiro
#include "optional_array_input.hpp"
#define KIR_OPTIONAL_ARRAY_INSTANTIATE(T) \
 template std::uint64_t optional_array_input::sum<T>(const T*) noexcept; \
 template std::uint64_t optional_array_input::counted<T>(const T*, std::size_t) noexcept; \
 template const T* optional_array_input::echo<T>(const T*) noexcept;
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::int8_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::int16_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::int32_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::int64_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::uint8_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::uint16_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::uint32_t)
KIR_OPTIONAL_ARRAY_INSTANTIATE(std::uint64_t)
#undef KIR_OPTIONAL_ARRAY_INSTANTIATE
