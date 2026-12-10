#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <utility>
namespace native_vault {
inline std::uint64_t live=0,created=0,released=0,moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
struct Vault {
 // @raii
 class Entry {
  using Number=std::uint64_t;
  std::unique_ptr<Number> value;
 public:
  explicit Entry(Number input) noexcept:value(std::make_unique<Number>(input)){++live;++created;}
  Entry(const Entry&)=delete;Entry& operator=(const Entry&)=delete;
  Entry(Entry&& other) noexcept:value(std::move(other.value)){++moves;}
  Entry& operator=(Entry&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);++moves;}return *this;}
  ~Entry() noexcept{if(value){--live;++released;}}
  Number read() const & noexcept{return *value;}
  void set(Number input) & noexcept{*value=input;}
  Entry clone() const & noexcept{return Entry(read());}
  bool same(const Entry& other) const & noexcept{return this==&other;}
  static Entry make(Number input) noexcept{return Entry(input);}
  static Number take(Entry input) noexcept{return input.read();}
  enum class State:std::uint8_t{Ready=7};
  struct Token {
   std::uint64_t value;
   explicit Token(std::uint64_t input) noexcept:value(input){}
   std::uint64_t read() const noexcept{return value;}
  };
 };
 using PublicEntry=Entry;
private:
 using Secret=Entry;
 class Hidden {public:explicit Hidden(std::uint64_t) noexcept{};std::uint64_t read() const noexcept{return 0;}};
};
}
namespace vault_alias {using Entry=::native_vault::Vault::Entry;typedef Entry Legacy;}
namespace vault_api {
using Store=::native_vault::Vault;
using Item=::vault_alias::Legacy;
using Token=Store::Entry::Token;
}
// @koichiro
// @spatial
// @initcheck
