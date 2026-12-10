#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <string>
#include <string_view>
#include <utility>
namespace view_refs {
using View=std::string_view;
using Frozen=const View;
inline std::uint64_t live=0,created=0,released=0,borrowed=0,moved=0,const_moved=0;
inline void reset() noexcept{live=0;created=0;released=0;borrowed=0;moved=0;const_moved=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t borrowed_count() noexcept{return borrowed;}
inline std::uint64_t moved_count() noexcept{return moved;}
inline std::uint64_t const_moved_count() noexcept{return const_moved;}
struct Payload {
 std::string text;View view;
 explicit Payload(View input) noexcept:text(input.empty()?std::string{}:std::string(input.data(),input.size())),view(text.data(),text.size()){}
};
// @raii
class Holder {
 std::unique_ptr<Payload> data;
public:
 explicit Holder(const View& input) noexcept:data(std::make_unique<Payload>(input)){++live;++created;++borrowed;}
 explicit Holder(View&& input) noexcept:data(std::make_unique<Payload>(input)){input={};++live;++created;++moved;}
 explicit Holder(Frozen&& input) noexcept:data(std::make_unique<Payload>(input)){++live;++created;++const_moved;}
 Holder(const Holder&)=delete;Holder& operator=(const Holder&)=delete;
 Holder(Holder&& other) noexcept:data(std::move(other.data)){}
 Holder& operator=(Holder&& other) noexcept{if(this!=&other){if(data){--live;++released;}data=std::move(other.data);}return *this;}
 ~Holder() noexcept{if(data){--live;++released;}}
 const View& read() const & noexcept{return data->view;}
 View& reference() & noexcept{return data->view;}
 View&& rvalue() & noexcept{return std::move(data->view);}
 const View&& const_rvalue() const & noexcept{return std::move(std::as_const(data->view));}
 const View& finish() const && noexcept{return data->view;}
 View&& finish_mutable() && noexcept{return std::move(data->view);}
 const View&& finish_const() const && noexcept{return std::move(std::as_const(data->view));}
 void write(std::string text) & noexcept{data->text=std::move(text);data->view=View(data->text.data(),data->text.size());}
};
// @borrows(value)
inline const View& read(const Holder& value) noexcept{return value.read();}
// @borrows(value)
inline View&& take(Holder&& value) noexcept{return std::move(value.reference());}
inline const View& echo(const View& input) noexcept{return input;}
inline View&& echo(View&& input) noexcept{return std::move(input);}
inline const View&& echo(Frozen&& input) noexcept{return std::move(input);}
inline View& lvalue(View&& input) noexcept{return input;}
inline View shift(View&& input) noexcept{if(!input.empty())input.remove_prefix(1);return input;}
inline std::string storage;
inline View stored_view;
inline void store(std::string&& input) noexcept{storage=std::move(input);stored_view=View(storage.data(),storage.size());}
inline View& global_reference() noexcept{return stored_view;}
inline const View& global_read() noexcept{return stored_view;}
inline View&& global_move() noexcept{return std::move(stored_view);}
struct Bridge {static const View&& global_const() noexcept{return std::move(std::as_const(stored_view));}};
inline void clear() noexcept{stored_view={};std::string{}.swap(storage);}
inline View empty;
inline View& empty_reference() noexcept{return empty;}
inline const View& empty_read() noexcept{return empty;}
inline View&& empty_move() noexcept{return std::move(empty);}
inline const View&& empty_const() noexcept{return std::move(std::as_const(empty));}
inline View make_view() noexcept{return stored_view;}
inline std::wstring_view& wide() noexcept{static std::wstring_view value;return value;}
inline std::string& wrong_string() noexcept{return storage;}
inline View& throwing(){return stored_view;}
inline void mutable_view(View&) noexcept{}
inline void volatile_view(volatile View&&) noexcept{}
}
// @koichiro
// @spatial
// @initcheck
