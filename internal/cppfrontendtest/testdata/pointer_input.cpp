// @koichiro
#include "pointer_input.hpp"
#define KIR_POINTER_INPUT_INSTANTIATE(T) \
 template T pointer_input::read<T>(const T*) noexcept; \
 template const T* pointer_input::echo<T>(const T*) noexcept; \
 template std::uint64_t pointer_input::sum<T>(const T*) noexcept; \
 template void pointer_input::out<T>(T*, const T*) noexcept;
KIR_POINTER_INPUT_INSTANTIATE(std::int8_t)
KIR_POINTER_INPUT_INSTANTIATE(std::int16_t)
KIR_POINTER_INPUT_INSTANTIATE(std::int32_t)
KIR_POINTER_INPUT_INSTANTIATE(std::int64_t)
KIR_POINTER_INPUT_INSTANTIATE(std::uint8_t)
KIR_POINTER_INPUT_INSTANTIATE(std::uint16_t)
KIR_POINTER_INPUT_INSTANTIATE(std::uint32_t)
KIR_POINTER_INPUT_INSTANTIATE(std::uint64_t)
#undef KIR_POINTER_INPUT_INSTANTIATE
