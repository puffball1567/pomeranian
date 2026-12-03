#pragma once
#include <array>
#include <cstddef>
#include <cstdint>
#include "native_counter.hpp"
namespace owner_argument_trace {
inline std::array<std::int64_t, 64> events{};
inline std::size_t length=0;
inline void Reset() noexcept {length=0;}
inline std::int64_t Step(std::int64_t tag,std::int64_t value) noexcept {
  if(length<events.size()){events[length]=tag;++length;}
  return value;
}
inline std::int64_t Count() noexcept{return static_cast<std::int64_t>(length);}
inline std::int64_t At(std::int64_t index) noexcept {
  if(index<0||static_cast<std::uint64_t>(index)>=length)return 0;
  return events[static_cast<std::size_t>(index)];
}
inline std::int64_t Moves() noexcept{return native_fixture::moved;}
}
