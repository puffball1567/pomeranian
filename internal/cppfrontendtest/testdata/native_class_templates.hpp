#pragma once
// @koichiro
#include <cstdint>
#include <utility>
#include <type_traits>
namespace class_templates {
enum class Mode : std::uint8_t { Ready=42 };
inline std::uint64_t live=0,created=0,released=0;
template<class T=std::int64_t, std::uint64_t Tag=42, bool Enabled=true,
         std::int64_t Delta=0> class Cell {
  T value{};
  bool valid=true;
public:
  Cell() noexcept(std::is_nothrow_default_constructible_v<T>) { ++live; ++created; }
  explicit Cell(T v) noexcept(std::is_nothrow_copy_constructible_v<T>) : value(v) { ++live; ++created; }
  Cell(const Cell&)=delete;
  Cell& operator=(const Cell&)=delete;
  Cell(Cell&& other) noexcept : value(std::move(other.value)),valid(other.valid) { other.valid=false; }
  Cell& operator=(Cell&& other) noexcept {
    if(this!=&other){if(valid){--live;++released;}value=std::move(other.value);valid=other.valid;other.valid=false;}return *this;
  }
  ~Cell() noexcept {if(valid){--live;++released;}}
  T read() const noexcept(std::is_nothrow_copy_constructible_v<T>) {return value;}
  void write(T v) noexcept(std::is_nothrow_copy_assignable_v<T>) {value=v;}
  T exchange(const T& v) noexcept(std::is_nothrow_copy_constructible_v<T> && std::is_nothrow_copy_assignable_v<T>) {T old=value;value=v;return old;}
  std::uint64_t tag() const noexcept {return Tag^static_cast<std::uint64_t>(Delta)^(Enabled?1U:0U);}
};
// @koichiro
inline void reset() noexcept {live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept {return live;}
inline std::uint64_t created_count() noexcept {return created;}
inline std::uint64_t released_count() noexcept {return released;}
template<class T> struct Copyable { T value{}; Copyable() noexcept=default; };
template<class T> class ThrowingMove {
public:
  ThrowingMove() noexcept=default;
  ThrowingMove(const ThrowingMove&)=delete;
  ThrowingMove& operator=(const ThrowingMove&)=delete;
  ThrowingMove(ThrowingMove&&) noexcept(false) {}
  ThrowingMove& operator=(ThrowingMove&&) noexcept(false) {return *this;}
};
template<class T> class ThrowingConstructor {
public:
  ThrowingConstructor() noexcept(false) {}
  ThrowingConstructor(const ThrowingConstructor&)=delete;
  ThrowingConstructor& operator=(const ThrowingConstructor&)=delete;
  ThrowingConstructor(ThrowingConstructor&&) noexcept=default;
  ThrowingConstructor& operator=(ThrowingConstructor&&) noexcept=default;
};
}
// @koichiro
// @spatial
// @initcheck
