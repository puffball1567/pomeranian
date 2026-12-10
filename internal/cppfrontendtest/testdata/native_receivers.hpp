#pragma once
// @koichiro
#include <cstdint>
#include <utility>
namespace native_receivers {
inline std::uint64_t live=0, created=0, released=0;
inline void reset() noexcept {live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
template<class T> class Owner {
 T value;
 bool active=true;
public:
 explicit Owner(T input) noexcept:value(input){++live;++created;}
 Owner(const Owner&)=delete;
 Owner& operator=(const Owner&)=delete;
 Owner(Owner&& other) noexcept:value(other.value),active(std::exchange(other.active,false)){}
 Owner& operator=(Owner&& other) noexcept {
  if(this!=&other){if(active){--live;++released;} value=other.value;active=std::exchange(other.active,false);}
  return *this;
 }
 ~Owner() noexcept {if(active){--live;++released;}}
 T read() const & noexcept{return value;}
 void replace(const T& input) & noexcept{value=input;}
 T finish() && noexcept{return value;}
 T finish() const && noexcept{return value;}
 std::uint64_t select() const & noexcept{return 1;}
 std::uint64_t select() & noexcept{return 2;}
 std::uint64_t select() && noexcept{return 3;}
 std::uint64_t select() const && noexcept{return 4;}
};
class Counter {
 std::uint64_t value;
public:
 explicit Counter(std::uint64_t input) noexcept:value(input){}
 std::uint64_t select() const & noexcept{return value+1;}
 std::uint64_t select() & noexcept{return value+2;}
 std::uint64_t select() && noexcept{return value+3;}
 std::uint64_t select() const && noexcept{return value+4;}
};
}
// @spatial
// @initcheck
// @koichiro
