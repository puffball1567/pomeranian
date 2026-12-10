#pragma once
// @koichiro
#include <cstdint>
#include <utility>
namespace native_args {
inline std::uint64_t live=0,created=0,released=0,moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
template<class T> class Cell {
 T value;
 bool active=true;
public:
 explicit Cell(T input) noexcept:value(input){++live;++created;}
 Cell(const Cell&)=delete;Cell& operator=(const Cell&)=delete;
 Cell(Cell&& other) noexcept:value(other.value),active(std::exchange(other.active,false)){++moves;}
 Cell& operator=(Cell&& other) noexcept{if(this!=&other){if(active){--live;++released;}value=other.value;active=std::exchange(other.active,false);++moves;}return *this;}
 ~Cell() noexcept{if(active){--live;++released;}}
 T read() const & noexcept{return value;}
 void write(T input) & noexcept{value=input;}
 void merge(const Cell& other) & noexcept{value=other.value;}
 void assign(Cell& other) const & noexcept{other.value=value;}
 bool same(const Cell& other) const & noexcept{return this==&other;}
 Cell clone_other(const Cell& other) const & noexcept{return Cell(other.value);}
};
template<class T> class Snapshot {
 Cell<T> value;
public:
 explicit Snapshot(const Cell<T>& source) noexcept:value(source.read()){}
 Snapshot(const Snapshot&)=delete;Snapshot& operator=(const Snapshot&)=delete;
 Snapshot(Snapshot&&) noexcept=default;Snapshot& operator=(Snapshot&&) noexcept=default;
 ~Snapshot() noexcept=default;
 void restore(Cell<T>& destination) const & noexcept{destination.write(value.read());}
};
template<class T> Cell<T> make(T input) noexcept{return Cell<T>(input);}
template<class T> T read(const Cell<T>& input) noexcept{return input.read();}
template<class T> void write(Cell<T>& destination,T value) noexcept{destination.write(value);}
template<class T> void copy(Cell<T>& destination,const Cell<T>& source) noexcept{destination.write(source.read());}
template<class T> bool same(const Cell<T>& left,const Cell<T>& right) noexcept{return &left==&right;}
template<class T> Cell<T> clone(const Cell<T>& input) noexcept{return Cell<T>(input.read());}
}
// @spatial
// @initcheck
// @koichiro
