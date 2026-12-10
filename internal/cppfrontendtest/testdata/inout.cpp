// @koichiro
#include "inout.hpp"
#define KIR_INOUT_INSTANTIATE(T) \
 template void inout_test::value<T>(T*, T) noexcept; \
 template void inout_test::reference<T>(T&, T) noexcept; \
 template void inout_test::buffer<T>(T*, std::size_t, T) noexcept; \
 template void inout_test::uncounted<T>(T*, T) noexcept; \
 template void inout_test::array_reference<T, 3>(std::array<T, 3>&, T) noexcept; \
 template void inout_test::partial<T>(T*, std::size_t, T) noexcept; \
 template void inout_test::reversed<T>(T, T*) noexcept;
KIR_INOUT_INSTANTIATE(std::int8_t)
KIR_INOUT_INSTANTIATE(std::int16_t)
KIR_INOUT_INSTANTIATE(std::int32_t)
KIR_INOUT_INSTANTIATE(std::int64_t)
KIR_INOUT_INSTANTIATE(std::uint8_t)
KIR_INOUT_INSTANTIATE(std::uint16_t)
KIR_INOUT_INSTANTIATE(std::uint32_t)
KIR_INOUT_INSTANTIATE(std::uint64_t)
#undef KIR_INOUT_INSTANTIATE
template void inout_test::array_reference<std::uint8_t, 0>(std::array<std::uint8_t, 0>&, std::uint8_t) noexcept;
template void inout_test::array_reference<std::uint8_t, 4096>(std::array<std::uint8_t, 4096>&, std::uint8_t) noexcept;
