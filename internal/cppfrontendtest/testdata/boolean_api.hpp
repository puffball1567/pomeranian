// @koichiro
#pragma once
#include "inout_status.hpp"

namespace boolean_api {
template<class T> void pointer_plain(T* value, const T& replacement, std::int32_t mode) noexcept {
  inout_status::pointer(value, replacement, true, mode);
}
template<class T> void reference_plain(T& value, const T& replacement, std::int32_t mode) noexcept {
  inout_status::reference(value, replacement, true, mode);
}
template<class T> void buffer_plain(T* values, std::size_t count, const T& replacement, std::int32_t mode) noexcept {
  inout_status::buffer(values, count, replacement, true, mode);
}
template<class T> void uncounted_plain(T* values, const T& replacement, std::int32_t mode) noexcept {
  inout_status::uncounted(values, replacement, true, mode);
}
template<class T, std::size_t N> void array_plain(std::array<T, N>& values, const T& replacement, std::int32_t mode) noexcept {
  inout_status::array(values, replacement, true, mode);
}
template<class T, std::size_t N> void span_plain(std::span<T, N> values, const T& replacement, std::int32_t mode) noexcept {
  inout_status::span(values, replacement, true, mode);
}
template<class T, class S> S output(T replacement, S code, std::int32_t mode, T* value) noexcept {
  inout_status::tick();
  if (mode != 1) *value = replacement;
  return code;
}
template<class T> void output_plain(T replacement, std::int32_t mode, T* value) noexcept {
  output(replacement, true, mode, value);
}
template<class T, class S> S output_buffer(T replacement, S code, std::int32_t mode, T* values, std::size_t count) noexcept {
  inout_status::tick();
  if (mode == 0) {
    for (std::size_t i = 0; i < count; ++i) values[i] = replacement;
  } else if (mode != 1 && count != 0) values[count - 1] = replacement;
  return code;
}
template<class T> void output_buffer_plain(T replacement, std::int32_t mode, T* values, std::size_t count) noexcept {
  output_buffer(replacement, true, mode, values, count);
}
void fields(bool input, std::int32_t mode, bool* mask, std::size_t count,
            bool& ready, std::uint8_t* tag) noexcept;
bool fields_status(bool input, bool code, std::int32_t mode, bool* mask,
                   std::size_t count, bool& ready, std::uint8_t* tag) noexcept;
bool ordered(bool code, std::span<bool, 3> values, const bool* original,
             std::size_t count) noexcept;
}
