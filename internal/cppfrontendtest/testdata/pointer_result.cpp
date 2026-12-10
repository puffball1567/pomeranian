// @koichiro
#include "pointer_result.hpp"
#define KIR_POINTER_INSTANTIATE(T) \
 template T* pointer_result::mut<T>(T) noexcept; \
 template const T* pointer_result::read<T>(T) noexcept; \
 template const T* pointer_result::borrow<T>(std::size_t, const T*) noexcept;
KIR_POINTER_INSTANTIATE(std::int8_t)
KIR_POINTER_INSTANTIATE(std::int16_t)
KIR_POINTER_INSTANTIATE(std::int32_t)
KIR_POINTER_INSTANTIATE(std::int64_t)
KIR_POINTER_INSTANTIATE(std::uint8_t)
KIR_POINTER_INSTANTIATE(std::uint16_t)
KIR_POINTER_INSTANTIATE(std::uint32_t)
KIR_POINTER_INSTANTIATE(std::uint64_t)
#undef KIR_POINTER_INSTANTIATE
