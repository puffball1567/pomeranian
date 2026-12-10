#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <string>
#include <string_view>
#include <utility>
namespace native_strings {
inline std::uint64_t live=0,created=0,released=0;
inline void reset() noexcept{live=0;created=0;released=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
// @raii
class Text {
 std::unique_ptr<std::string> value;
public:
 explicit Text(std::string input) noexcept:value(std::make_unique<std::string>(std::move(input))){++live;++created;}
 explicit Text(std::string_view input) noexcept:Text(input.empty()?std::string{}:std::string(input.data(),input.size())){}
 Text(const Text&)=delete;Text& operator=(const Text&)=delete;
 Text(Text&& n) noexcept:value(std::move(n.value)){}
 Text& operator=(Text&& n) noexcept{if(this!=&n){if(value){--live;++released;}value=std::move(n.value);}return *this;}
 ~Text() noexcept{if(value){--live;++released;}}
 std::string copy() const & noexcept{return *value;}
 const std::string& read() const & noexcept{return *value;}
 std::string& reference() & noexcept{return *value;}
 std::string&& rvalue() & noexcept{return std::move(*value);}
 const std::string&& const_rvalue() const & noexcept{return std::move(std::as_const(*value));}
 std::string_view view() const & noexcept{return std::string_view(value->data(),value->size());}
 std::string_view empty_view() const & noexcept{return {};}
 void write(std::string input) & noexcept{*value=std::move(input);}
 void write_view(std::string_view input) & noexcept{if(input.empty())value->clear();else value->assign(input.data(),input.size());}
 bool equal(const std::string& input) const & noexcept{return *value==input;}
 const std::string& finish() const && noexcept{return *value;}
 std::string&& finish_mutable() && noexcept{return std::move(*value);}
 const std::string&& finish_const() const && noexcept{return std::move(std::as_const(*value));}
 static Text create(std::string_view input) noexcept{return Text(input);}
 const std::string_view& bad_view_reference() const & noexcept{static const std::string_view empty{};return empty;}
 std::wstring wide() const & noexcept{return {};}
 const std::string& throwing() const & {return *value;}
 const std::string& deleted() const & noexcept=delete;
private:
 const std::string& hidden() const & noexcept{return *value;}
};
using Alias=Text;
// @borrows(value)
inline const std::string& read(const Alias& value) noexcept{return value.read();}
// @borrows(value)
inline const std::string& take(Text&& value) noexcept{return value.read();}
// @borrows(value)
inline std::string_view append(Text& value,std::string_view suffix) noexcept{if(!suffix.empty())value.reference().append(suffix.data(),suffix.size());return value.view();}
}
// @koichiro
// @spatial
// @initcheck
