#pragma once
// @koichiro
#include <cstdint>
#include <utility>
namespace native_results {
inline std::uint64_t live=0,created=0,released=0,moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
template<class T> class Snapshot;
template<class T> class Owner {
 T value;
 bool active=true;
public:
 explicit Owner(T input) noexcept:value(input){++live;++created;}
 Owner(const Owner&)=delete;
 Owner& operator=(const Owner&)=delete;
 Owner(Owner&& other) noexcept:value(other.value),active(std::exchange(other.active,false)){++moves;}
 Owner& operator=(Owner&& other) noexcept {
  if(this!=&other){if(active){--live;++released;}value=other.value;active=std::exchange(other.active,false);++moves;}
  return *this;
 }
 ~Owner() noexcept{if(active){--live;++released;}}
 T read() const & noexcept{return value;}
 Owner clone() const & noexcept{return Owner(value);}
 const Owner& reference() const & noexcept{return *this;}
 Owner set_clone(const T& input) & noexcept{value=input;return Owner(value);}
 Snapshot<T> freeze(T input) && noexcept;
};
template<class T> class Snapshot {
 Owner<T> value;
public:
 explicit Snapshot(T input) noexcept:value(input){}
 Snapshot(const Snapshot&)=delete;
 Snapshot& operator=(const Snapshot&)=delete;
 Snapshot(Snapshot&&) noexcept=default;
 Snapshot& operator=(Snapshot&&) noexcept=default;
 ~Snapshot() noexcept=default;
 T read() const & noexcept{return value.read();}
 Owner<T> thaw() && noexcept{return std::move(value);}
};
template<class T> Snapshot<T> Owner<T>::freeze(T input) && noexcept{return Snapshot<T>(input);}
template<class T> Owner<T> make(T input) noexcept{return Owner<T>(input);}
template<class T> Owner<T> from_ref(const T& input) noexcept{return Owner<T>(input);}
// Ordinary class results are also discoverable without specialization metadata.
class Packet {
 std::uint64_t value;
public:
 explicit Packet(std::uint64_t input) noexcept:value(input){}
 Packet clone() const & noexcept{return Packet(value);}
 std::uint64_t read() const & noexcept{return value;}
 static Packet make(std::uint64_t input) noexcept{return Packet(input);}
};
inline Packet make_packet(std::uint64_t input) noexcept{return Packet(input);}
}
// @spatial
// @initcheck
// @koichiro
