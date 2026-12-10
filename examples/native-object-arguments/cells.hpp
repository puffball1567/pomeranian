#pragma once
// @koichiro
#include <cstdint>
namespace example {
class Cell {
 std::uint64_t value;
public:
 explicit Cell(std::uint64_t input) noexcept:value(input){}
 std::uint64_t read() const & noexcept{return value;}
 void merge(const Cell& source) & noexcept{value=source.value;}
};
using ReadOnly = const Cell&;
using Mutable = Cell&;
class Mirror {
 Cell value;
public:
 explicit Mirror(ReadOnly source) noexcept:value(source.read()){}
 void restore(Mutable target) const & noexcept{target.merge(value);}
};
inline Cell make(std::uint64_t input) noexcept{return Cell(input);}
inline std::uint64_t read(ReadOnly source) noexcept{return source.read();}
inline void copy(Mutable target,ReadOnly source) noexcept{target.merge(source);}
inline bool same(ReadOnly left,ReadOnly right) noexcept{return &left==&right;}
}
// @spatial
// @initcheck
// @koichiro
