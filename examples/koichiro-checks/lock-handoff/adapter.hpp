#pragma once
#include <pthread.h>
#include <cstddef>
#include <cstdint>

struct CounterState {
  pthread_mutex_t mutex;
  std::uint64_t value;
};

inline void enter_counter(CounterState* target) noexcept {
  pthread_mutex_lock(&target->mutex);
  return;
}

inline std::uint64_t read_counter(const CounterState* reader) noexcept {
  return reader->value;
}

inline void leave_counter(CounterState* owner) noexcept {
  pthread_mutex_unlock(&owner->mutex);
  return;
}

// @koichiro
// @borrows(input)
inline std::uint64_t sum_counter(const std::uint64_t* input, std::size_t count) noexcept {
  CounterState state{PTHREAD_MUTEX_INITIALIZER, 0};
  CounterState* const handle = &state;
  for (std::size_t i = 0; i < count; ++i) state.value += input[i];
  enter_counter(handle);
  const std::uint64_t result = read_counter(handle);
  leave_counter(handle);
  pthread_mutex_destroy(&state.mutex);
  return result;
}
