#pragma once
#include <cstddef>
#include <cstdint>
#include <cstdlib>

// @allocator buffers::heap { alloc: malloc, free: free }
struct NativeBuffer {
  std::uint32_t refs;
  std::uint64_t value;
};

// @owns
inline NativeBuffer* make_buffer(std::uint64_t value) noexcept {
  auto* buffer = static_cast<NativeBuffer*>(malloc(sizeof(NativeBuffer)));
  if (buffer == nullptr) return nullptr;
  buffer->refs = 1;
  buffer->value = value;
  return buffer;
}

inline void retain_buffer(NativeBuffer* buffer) noexcept {
  ++buffer->refs;
}

// @frees(buffer)
inline void destroy_buffer(NativeBuffer* buffer) noexcept {
  free(buffer);
}

// @frees(buffer)
inline void release_buffer(NativeBuffer* buffer) noexcept {
  if (--buffer->refs == 0) destroy_buffer(buffer);
}

inline std::uint64_t read_buffer(NativeBuffer* buffer, bool empty_result) noexcept {
  retain_buffer(buffer);
  if (empty_result) {
    release_buffer(buffer);
    return 0;
  }
  const auto value = buffer->value;
  release_buffer(buffer);
  return value;
}

// @borrows(input)
inline std::uint64_t read_shared(const std::uint64_t* input, std::size_t count) noexcept {
  if (count == 0) return 0;
  auto* buffer = make_buffer(input[0]);
  if (buffer == nullptr) return 0;
  const auto value = read_buffer(buffer, count == 1);
  release_buffer(buffer);
  return value;
}
