#pragma once
// @koichiro
#include <array>
#include <cstddef>
#include <cstdint>
namespace example {
template<class T, std::size_t Capacity> class RegisterBank {
  std::array<T, Capacity> storage{};
public:
  RegisterBank() noexcept=default;
  RegisterBank(const RegisterBank&)=delete;
  RegisterBank& operator=(const RegisterBank&)=delete;
  RegisterBank(RegisterBank&&) noexcept=default;
  RegisterBank& operator=(RegisterBank&&) noexcept=default;
  T read(std::uint32_t index) const noexcept {
    if(index<storage.size())return storage.at(index);
    return T{};
  }
  void write(std::uint32_t index,T value) noexcept {
    if(index<storage.size())storage.at(index)=value;
  }
};
}
// @koichiro
// @spatial
// @initcheck
