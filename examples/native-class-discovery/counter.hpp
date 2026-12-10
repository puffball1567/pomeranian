// @koichiro
#pragma once
#include <cstdint>
#include <memory>
#include <new>
namespace demo {
class Counter {
  std::unique_ptr<std::uint64_t[]> values;
public:
  explicit Counter(std::uint64_t value) noexcept
    :values(new(std::nothrow) std::uint64_t[1]{value}){}
  Counter(const Counter&)=delete;
  Counter& operator=(const Counter&)=delete;
  Counter(Counter&&) noexcept=default;
  Counter& operator=(Counter&&) noexcept=default;
  ~Counter() noexcept=default;
  bool has() const noexcept{return values!=nullptr;}
  std::uint64_t read() const noexcept{return values?values[0]:0;}
  void add(std::uint64_t step) noexcept{if(values){values[0]+=step;}}
};
}
// @spatial
// @initcheck
// @koichiro
