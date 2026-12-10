// @koichiro
#pragma once
#include "native_enums.hpp"
#include <memory>
#include <new>
#include <utility>
namespace enum_cells {
inline std::uint64_t live=0,created=0,released=0;
// @raii
class Slot {
  std::unique_ptr<enum_fixture::U64[]> data;
public:
  explicit Slot(enum_fixture::U64 value) noexcept:data(new(std::nothrow) enum_fixture::U64[1]{value}){if(data){++live;++created;}}
  Slot(const Slot&)=delete;Slot& operator=(const Slot&)=delete;
  Slot(Slot&&) noexcept=default;
  Slot& operator=(Slot&& other) noexcept{if(this!=&other){if(data){--live;++released;}data=std::move(other.data);}return *this;}
  ~Slot() noexcept{if(data){--live;++released;}}
  bool has() const noexcept{return data!=nullptr;}
  enum_fixture::U64 read() const noexcept{return data?data[0]:enum_fixture::U64::Zero;}
  void set(enum_fixture::U64 value) noexcept{if(data){data[0]=value;}}
};
class Holder {
  Slot data;
  Holder(enum_fixture::U64&)=delete;
  Holder(enum_fixture::I8&)=delete;
public:
  explicit Holder(const enum_fixture::U64& value) noexcept:data(value){}
  explicit Holder(const enum_fixture::I8& value) noexcept:data(static_cast<enum_fixture::U64>(static_cast<std::uint64_t>(value))){}
  Holder(const Holder&)=delete;Holder& operator=(const Holder&)=delete;
  Holder(Holder&&) noexcept=default;Holder& operator=(Holder&&) noexcept=default;
  ~Holder() noexcept=default;
  bool has() const noexcept{return data.has();}
  enum_fixture::U64 read() const noexcept{return data.read();}
  void set(const enum_fixture::U64& value) noexcept{data.set(value);}
  enum_fixture::U64 exchange(enum_fixture::U64 value) noexcept{const auto old=data.read();data.set(value);return old;}
  enum_fixture::I8 i8(const enum_fixture::I8& value) const noexcept{return value;}
  enum_fixture::I16 i16(const enum_fixture::I16& value) const noexcept{return value;}
  enum_fixture::I32 i32(const enum_fixture::I32& value) const noexcept{return value;}
  enum_fixture::I64 i64(const enum_fixture::I64& value) const noexcept{return value;}
  enum_fixture::U8 u8(const enum_fixture::U8& value) const noexcept{return value;}
  enum_fixture::U16 u16(const enum_fixture::U16& value) const noexcept{return value;}
  enum_fixture::U32 u32(const enum_fixture::U32& value) const noexcept{return value;}
  enum_fixture::U64 u64(const enum_fixture::U64& value) const noexcept{return value;}
  enum_fixture::U64 select(enum_fixture::U64 value) const noexcept{return value;}
  enum_fixture::U64 select(const enum_fixture::U64& value) const noexcept{return value;}
};
inline bool reset() noexcept{if(live!=0)return false;created=0;released=0;return true;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
}
// @spatial
// @initcheck
// @koichiro
