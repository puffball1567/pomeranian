// @koichiro
#pragma once
#include <cstdint>
#include <memory>
#include <new>
#include <utility>
namespace scalar_cells {
inline std::uint64_t live=0,created=0,released=0;
// @raii
template<class T> class Slot {
  std::unique_ptr<T[]> data;
public:
  explicit Slot(const T& value) noexcept:data(new(std::nothrow) T[1]{value}){if(data){++live;++created;}}
  Slot(const Slot&)=delete;Slot& operator=(const Slot&)=delete;
  Slot(Slot&&) noexcept=default;
  Slot& operator=(Slot&& other) noexcept{if(this!=&other){if(data){--live;++released;}data=std::move(other.data);}return *this;}
  ~Slot() noexcept{if(data){--live;++released;}}
  bool has() const noexcept{return data!=nullptr;}
  T read() const noexcept{return data?data[0]:T{};}
  void set(const T& value) noexcept{if(data){data[0]=value;}}
};
class Cell32 {
  Slot<float> data;
  Cell32(float&)=delete;
public:
  explicit Cell32(const float& value) noexcept:data(value){}
  Cell32(const Cell32&)=delete;Cell32& operator=(const Cell32&)=delete;
  Cell32(Cell32&&) noexcept=default;Cell32& operator=(Cell32&&) noexcept=default;
  ~Cell32() noexcept=default;
  bool has() const noexcept{return data.has();}
  float read() const noexcept{return data.read();}
  void set(const float& value) noexcept{data.set(value);}
  float exchange(float value) noexcept{const auto old=data.read();data.set(value);return old;}
};
class Cell64 {
  Slot<double> data;
  Cell64(double&)=delete;
public:
  explicit Cell64(const double& value) noexcept:data(value){}
  Cell64(const Cell64&)=delete;Cell64& operator=(const Cell64&)=delete;
  Cell64(Cell64&&) noexcept=default;Cell64& operator=(Cell64&&) noexcept=default;
  ~Cell64() noexcept=default;
  bool has() const noexcept{return data.has();}
  double read() const noexcept{return data.read();}
  void set(const double& value) noexcept{data.set(value);}
  double exchange(double value) noexcept{const auto old=data.read();data.set(value);return old;}
};
class Echo {
  Slot<std::uint8_t> data;
public:
  Echo() noexcept:data(std::uint8_t{0}){}
  Echo(const Echo&)=delete;Echo& operator=(const Echo&)=delete;
  Echo(Echo&&) noexcept=default;Echo& operator=(Echo&&) noexcept=default;
  ~Echo() noexcept=default;
  bool has() const noexcept{return data.has();}
  std::int8_t i8(const std::int8_t& v) const noexcept{return v;}
  std::int16_t i16(const std::int16_t& v) const noexcept{return v;}
  std::int32_t i32(const std::int32_t& v) const noexcept{return v;}
  std::int64_t i64(const std::int64_t& v) const noexcept{return v;}
  std::uint8_t u8(const std::uint8_t& v) const noexcept{return v;}
  std::uint16_t u16(const std::uint16_t& v) const noexcept{return v;}
  std::uint32_t u32(const std::uint32_t& v) const noexcept{return v;}
  std::uint64_t u64(const std::uint64_t& v) const noexcept{return v;}
  bool boolean(const bool& v) const noexcept{return v;}
  float f32(const float& v) const noexcept{return v;}
  double f64(const double& v) const noexcept{return v;}
};
inline bool reset() noexcept{if(live!=0)return false;created=0;released=0;return true;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
}
// @spatial
// @initcheck
// @koichiro
