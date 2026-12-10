#pragma once
// @koichiro
#include <array>
#include <cstdint>
#include <string>
#include <memory>
#include <type_traits>
#include <utility>
namespace member_templates {
inline std::uint64_t live=0,created=0,released=0,moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
// @raii
template<class T> class Owner {
 std::unique_ptr<T> value;
public:
 explicit Owner(T input) noexcept:value(std::make_unique<T>(input)){++live;++created;}
 Owner(const Owner&)=delete;Owner& operator=(const Owner&)=delete;
 Owner(Owner&& other) noexcept:value(std::move(other.value)){++moves;}
 Owner& operator=(Owner&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);++moves;}return *this;}
 ~Owner() noexcept{if(value){--live;++released;}}
 T read() const & noexcept{return T{};}
 template<class U> U read() const & noexcept{static_assert(std::is_same_v<T,U>);return *value;}
 template<class U> void write(U input) & noexcept{static_assert(std::is_same_v<T,U>);*value=input;}
 template<class U> U exchange(const U& input) & noexcept{static_assert(std::is_same_v<T,U>);const auto old=*value;*value=input;return old;}
 template<class U,std::uint64_t Tag,bool Choose,std::int64_t Delta> U select(U input) const & noexcept{
  static_assert(std::is_same_v<T,U>);static_assert(Tag==UINT64_MAX&&Delta==INT64_MIN);return Choose?*value:input;
 }
 template<class U> Owner<U> clone() const & noexcept{static_assert(std::is_same_v<T,U>);return Owner<U>(*value);}
 template<class U> Owner<U> consume_clone() && noexcept{static_assert(std::is_same_v<T,U>);return Owner<U>(*value);}
 // @borrows(other)
 template<class U> void copy_from(const Owner<U>& other) & noexcept{static_assert(std::is_same_v<T,U>);*value=*other.value;}
 template<class U> U consume_argument(Owner<U> input) & noexcept{static_assert(std::is_same_v<T,U>);return *input.value;}
 template<std::uint64_t Tag,bool Enabled,std::int64_t Delta> std::uint64_t tag() const && noexcept{return Tag^static_cast<std::uint64_t>(Delta)^(Enabled?1U:0U);}
 template<class U> U throwing() const & {return static_cast<U>(*value);}
 template<class U=T,bool UseStored=true> U defaults(U input) const & noexcept{static_assert(std::is_same_v<T,U>);return UseStored?*value:input;}
 template<class U> U constrained() const & noexcept requires std::is_same_v<T,U>{return *value;}
 template<class U> std::uint64_t kind() const & noexcept{
  if constexpr(std::is_same_v<U,std::string>){return 20;}
  else if constexpr(std::is_same_v<U,std::array<std::array<std::string,3>,2>>){return 22;}
  else{return 0;}
 }
 template<class U> U unavailable() const & noexcept=delete;
};
}
// @koichiro
// @spatial
// @initcheck
