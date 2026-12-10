// @koichiro file
// @spatial file
// @initcheck file
#include <atomic>
#include <cstdint>
#include <future>
#include <iostream>
#include <memory>
#include <utility>

std::int64_t add(const std::shared_ptr<std::atomic<std::int64_t>> counter) {
  for (int i = 0; i < 32; ++i) counter->fetch_add(1, std::memory_order_relaxed);
  return 32;
}

std::int64_t after_publication(const std::shared_ptr<std::atomic<std::int64_t>> flag) {
  flag->wait(0, std::memory_order_acquire);
  return flag->load(std::memory_order_acquire);
}

std::int64_t survive(const std::shared_ptr<std::atomic<bool>> flag) {
  bool expected = false;
  if (!flag->compare_exchange_strong(expected, true, std::memory_order_acq_rel) || expected ||
      flag->compare_exchange_weak(expected, false, std::memory_order_acquire) || !expected || !flag->exchange(false)) return -1;
  flag->notify_one();
  return 6;
}

// @borrows(source)
template<auto Worker, class T> auto run(const std::shared_ptr<std::atomic<T>>& source) {
  auto argument = source;
  return std::async(std::launch::async, Worker, std::move(argument));
}

std::int64_t one_round() {
  auto counter = std::make_shared<std::atomic<std::int64_t>>(0);
  auto left = run<add>(counter);
  auto right = run<add>(counter);
  for (int i = 0; i < 32; ++i) counter->fetch_add(1, std::memory_order_relaxed);
  if (left.get() != 32 || right.get() != 32) return -2;
  std::atomic<std::uint8_t> bits{12};
  if (bits.fetch_or(3, std::memory_order_relaxed) != 12 || bits.fetch_and(10, std::memory_order_acq_rel) != 15 ||
      bits.fetch_xor(11, std::memory_order_release) != 10 || bits.fetch_sub(2, std::memory_order_relaxed) != 1 ||
      bits.load(std::memory_order_acquire) != 255) return -10;
  auto ready = std::make_shared<std::atomic<std::int64_t>>(0);
  auto first = run<after_publication>(ready);
  auto second = run<after_publication>(ready);
  ready->store(20, std::memory_order_release);
  ready->notify_all();
  ready.reset();
  auto flag = std::make_shared<std::atomic<bool>>(false);
  auto final = run<survive>(flag);
  flag.reset();
  const auto released = first.get() + second.get();
  return counter->load(std::memory_order_acquire) + released + final.get();
}

int main() {
  std::int64_t total = 0;
  for (int i = 0; i < 16; ++i) total += one_round();
  std::cout << total << '\n';
}