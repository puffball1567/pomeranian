// @koichiro
#include "argument_order.hpp"
#define KIR_ORDER_INSTANTIATE(T) \
 template std::int32_t argument_order::reorder<T>(std::uint32_t*, std::size_t, const T*, std::size_t, std::uint16_t*, T, std::size_t, T*) noexcept; \
 template std::int32_t argument_order::ref<T>(std::uint32_t&, std::size_t, const T*, std::size_t, std::uint16_t*, T, std::size_t, T*) noexcept;
KIR_ORDER_INSTANTIATE(std::int8_t)
KIR_ORDER_INSTANTIATE(std::int16_t)
KIR_ORDER_INSTANTIATE(std::int32_t)
KIR_ORDER_INSTANTIATE(std::int64_t)
KIR_ORDER_INSTANTIATE(std::uint8_t)
KIR_ORDER_INSTANTIATE(std::uint16_t)
KIR_ORDER_INSTANTIATE(std::uint32_t)
KIR_ORDER_INSTANTIATE(std::uint64_t)
#undef KIR_ORDER_INSTANTIATE
