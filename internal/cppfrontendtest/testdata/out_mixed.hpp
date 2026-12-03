#pragma once
#include <cstdint>
#include <cstddef>
namespace out_mixed {
template<class T> void plain(T input, std::int32_t mode, std::uint16_t* tail, std::size_t ntail, std::uint32_t* written, T* data, std::size_t ndata) noexcept {
  if (mode == 0) {
    for (std::size_t i = 0; i < ndata; ++i) data[i] = input;
    for (std::size_t i = 0; i < ntail; ++i) tail[i] = 11;
    *written = static_cast<std::uint32_t>(ndata);
  }
  if (mode == 2) {
    if (ndata != 0) data[ndata - 1] = input;
    if (ntail != 0) tail[ntail - 1] = 13;
    *written = ndata != 0 ? 1 : 0;
  }
}
template<class T> std::int32_t status(T input, std::int32_t mode, std::uint16_t* tail, std::size_t ntail, std::uint32_t* written, T* data, std::size_t ndata) noexcept {
  plain(input, mode, tail, ntail, written, data, ndata);
  return mode == 1 ? -17 : (mode == 2 ? 29 : 0);
}
template<class T> void ref_plain(T input, std::int32_t mode, std::uint16_t* tail, std::size_t ntail, std::uint32_t& written, T* data, std::size_t ndata) noexcept {
  plain(input, mode, tail, ntail, &written, data, ndata);
}
template<class T> std::int32_t ref_status(T input, std::int32_t mode, std::uint16_t* tail, std::size_t ntail, std::uint32_t& written, T* data, std::size_t ndata) noexcept {
  return status(input, mode, tail, ntail, &written, data, ndata);
}
}
