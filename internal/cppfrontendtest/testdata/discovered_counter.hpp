// @koichiro
#pragma once
#include <cstdint>
#include <memory>
#include <new>
#include <utility>
namespace discovered_objects {
inline std::uint64_t live=0,created=0,released=0;
class Counter {
  std::unique_ptr<std::uint64_t[]> data;
  bool active=false;
public:
  explicit Counter(std::uint64_t n) noexcept
    :data(new(std::nothrow) std::uint64_t[2]{n,n^std::uint64_t{31}}),active(data!=nullptr) {
    if(active){++live;++created;}
  }
  explicit Counter(bool flag) noexcept:Counter(std::uint64_t{flag?7u:3u}){}
  Counter(const Counter&)=delete;
  Counter& operator=(const Counter&)=delete;
  Counter(Counter&& other) noexcept:data(std::move(other.data)),active(std::exchange(other.active,false)){}
  Counter& operator=(Counter&& other) noexcept {
    if(this!=&other){if(active){--live;++released;}data=std::move(other.data);active=std::exchange(other.active,false);}
    return *this;
  }
  ~Counter() noexcept{if(active){--live;++released;}}
  bool has() const noexcept{return active;}
  std::uint64_t read() const noexcept{return data?data[0]:0;}
  std::uint64_t read() noexcept{return data?data[0]^std::uint64_t{85}:0;}
  void add(std::uint64_t n) noexcept{if(data){data[0]+=n;}}
  void add(bool n) noexcept{if(data){data[0]+=n?5u:2u;}}
  static std::uint64_t marker() noexcept{return 41;}
private:
  void hidden() noexcept{}
};
inline bool reset() noexcept{if(live!=0)return false;created=0;released=0;return true;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
}
// @spatial
// @initcheck
// @koichiro
