package kir

// Pass the buffer and extent from the same array. Check the full index
// width before any pointer arithmetic.
const cppFreestandingArrayAccess = `
// @counted_by(buffer: length)
template <typename T>
static inline T& kir_freestanding_array_element(T* buffer, std::size_t length, std::uint64_t slot) noexcept {
  if (slot < length) { return buffer[slot]; }
  else { kir_trap(); }
}

template <typename T, std::size_t N, typename I>
static inline T& kir_array_at(std::array<T, N>& value, I index) noexcept {
  if constexpr (std::is_signed_v<I>) { if (index < 0) kir_trap(); }
  return kir_freestanding_array_element(value.data(), value.size(), static_cast<std::uint64_t>(index));
}

template <typename T, std::size_t N, typename I>
static inline const T& kir_array_at(const std::array<T, N>& value, I index) noexcept {
  if constexpr (std::is_signed_v<I>) { if (index < 0) kir_trap(); }
  return kir_freestanding_array_element(value.data(), value.size(), static_cast<std::uint64_t>(index));
}

`
