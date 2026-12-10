#pragma once
#include <pthread.h>
#include <cstddef>
#include <cstdint>

// @koichiro
// @borrows(input)
inline std::uint64_t sum_locked(const std::uint64_t* input, std::size_t count) noexcept {
  struct Counter {
    pthread_mutex_t mutex;
    std::uint64_t value;
  };
  Counter state{PTHREAD_MUTEX_INITIALIZER, 0};
  pthread_mutex_t before = PTHREAD_MUTEX_INITIALIZER;
  pthread_mutex_t after = PTHREAD_MUTEX_INITIALIZER;
  pthread_mutex_lock(&before);
  pthread_mutex_lock(&after);
  pthread_mutex_lock(&state.mutex);
  for (std::size_t i = 0; i < count; ++i) state.value += input[i];
  const std::uint64_t total = state.value;
  pthread_mutex_unlock(&state.mutex);
  pthread_mutex_unlock(&after);
  pthread_mutex_unlock(&before);
  pthread_mutex_destroy(&state.mutex);
  pthread_mutex_destroy(&after);
  pthread_mutex_destroy(&before);
  return total;
}
