// @koichiro
#include "optional_pointer.hpp"
#define KIR_OPTIONAL_INSTANTIATE(T) \
 template T* optional_pointer::mut<T>(T, std::int32_t) noexcept; \
 template const T* optional_pointer::read<T>(T, std::int32_t) noexcept;
KIR_OPTIONAL_INSTANTIATE(std::int8_t)
KIR_OPTIONAL_INSTANTIATE(std::int16_t)
KIR_OPTIONAL_INSTANTIATE(std::int32_t)
KIR_OPTIONAL_INSTANTIATE(std::int64_t)
KIR_OPTIONAL_INSTANTIATE(std::uint8_t)
KIR_OPTIONAL_INSTANTIATE(std::uint16_t)
KIR_OPTIONAL_INSTANTIATE(std::uint32_t)
KIR_OPTIONAL_INSTANTIATE(std::uint64_t)
#undef KIR_OPTIONAL_INSTANTIATE
