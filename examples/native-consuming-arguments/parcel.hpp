#pragma once
// @koichiro
#include <cstdint>
#include <memory>
namespace example {
// @raii
class Parcel {
 std::unique_ptr<std::uint64_t> value;
public:
 explicit Parcel(std::uint64_t input) noexcept:value(std::make_unique<std::uint64_t>(input)){}
 Parcel(const Parcel&)=delete;Parcel& operator=(const Parcel&)=delete;
 Parcel(Parcel&&) noexcept=default;Parcel& operator=(Parcel&&) noexcept=default;
 std::uint64_t read() const & noexcept{return *value;}
};
using Rvalue=Parcel&&;
using ConstRvalue=const Parcel&&;
inline Parcel make(std::uint64_t input) noexcept{return Parcel(input);}
inline std::uint64_t take_value(Parcel input) noexcept{return input.read();}
inline std::uint64_t take_rvalue(Rvalue input) noexcept{return input.read();}
inline std::uint64_t take_const(ConstRvalue input) noexcept{return input.read();}
}
// @spatial
// @initcheck
// @koichiro
