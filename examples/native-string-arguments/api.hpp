#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <string>
#include <string_view>
#include <utility>
namespace string_arguments {
using Bytes=std::string;
using Frozen=const Bytes;
using View=std::string_view;
inline std::uint64_t live=0,created=0,released=0,moves=0,const_moves=0,views=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;const_moves=0;views=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
inline std::uint64_t const_move_count() noexcept{return const_moves;}
inline std::uint64_t view_count() noexcept{return views;}
// @raii
class Text {
 std::unique_ptr<Bytes> data;
public:
 explicit Text(Bytes&& input) noexcept:data(std::make_unique<Bytes>(std::move(input))){++live;++created;++moves;}
 explicit Text(Frozen&& input) noexcept:data(std::make_unique<Bytes>(input)){++live;++created;++const_moves;}
 explicit Text(const View& input) noexcept:data(std::make_unique<Bytes>()){if(!input.empty())data->assign(input.data(),input.size());++live;++created;++views;}
 Text(const Text&)=delete;Text& operator=(const Text&)=delete;
 Text(Text&& other) noexcept:data(std::move(other.data)){}
 Text& operator=(Text&& other) noexcept{if(this!=&other){if(data){--live;++released;}data=std::move(other.data);}return *this;}
 ~Text() noexcept{if(data){--live;++released;}}
 const Bytes& read() const & noexcept{return *data;}
 const Bytes& replace(Bytes&& input) & noexcept{*data=std::move(input);++moves;return *data;}
 const Bytes& replace(Frozen&& input) & noexcept{*data=input;++const_moves;return *data;}
 View replace(const View& input) & noexcept{if(input.empty())data->clear();else data->assign(input.data(),input.size());++views;return View(*data);}
 bool equal(const View& input) const & noexcept{return View(*data)==input;}
 static Text create(Bytes&& input) noexcept{return Text(std::move(input));}
 static Text create(Frozen&& input) noexcept{return Text(std::move(input));}
 static Text create(const View& input) noexcept{return Text(input);}
 void mutable_view(View&) & noexcept{}
 void rvalue_view(View&&) & noexcept{}
 void mutable_string(Bytes&) & noexcept{}
 void throwing(Bytes&&) & {}
 void deleted(Bytes&&) & noexcept=delete;
private:
 void hidden(Bytes&&) & noexcept{}
};
inline const Bytes& replace(Text& owner,Bytes&& input) noexcept{return owner.replace(std::move(input));}
inline const Bytes& replace(Text& owner,Frozen&& input) noexcept{return owner.replace(std::move(input));}
inline View replace(Text& owner,const View& input) noexcept{return owner.replace(input);}
}
// @koichiro
// @spatial
// @initcheck
