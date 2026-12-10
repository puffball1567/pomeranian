#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <type_traits>
#include <utility>
namespace example {
// @raii
class Cell {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Cell(std::uint64_t input) noexcept:value(std::make_unique<std::uint64_t>(input)){}
 Cell(const Cell&)=delete;Cell& operator=(const Cell&)=delete;
 Cell(Cell&&) noexcept=default;Cell& operator=(Cell&&) noexcept=default;
 ~Cell() noexcept=default;
 std::uint64_t read() const & noexcept{return 0;}
 template<class U,std::uint64_t Offset=0> U read() const & noexcept{static_assert(std::is_same_v<U,std::uint64_t>);return *value+Offset;}
 template<class U> void write(U input) & noexcept{static_assert(std::is_same_v<U,std::uint64_t>);*value=input;}
 template<class U> Cell clone() const & noexcept{static_assert(std::is_same_v<U,std::uint64_t>);return Cell(*value);}
 template<class U> U take() && noexcept{static_assert(std::is_same_v<U,std::uint64_t>);return *value;}
};
}
// @koichiro
// @spatial
// @initcheck
