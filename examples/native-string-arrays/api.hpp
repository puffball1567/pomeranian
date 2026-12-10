#pragma once
// @koichiro
#include <array>
#include <cstdint>
#include <memory>
#include <string>
#include <string_view>
#include <utility>
namespace string_arrays {
using Rows = std::array<std::string, 2>;
using Grid = std::array<Rows, 2>;
using Empty = std::array<std::string, 0>;
inline std::uint64_t live=0, created=0, released=0, borrowed=0, moved=0, const_moved=0, valued=0;
inline void reset() noexcept {live=created=released=borrowed=moved=const_moved=valued=0;}
inline std::uint64_t live_count() noexcept {return live;}
inline std::uint64_t created_count() noexcept {return created;}
inline std::uint64_t released_count() noexcept {return released;}
inline std::uint64_t borrowed_count() noexcept {return borrowed;}
inline std::uint64_t moved_count() noexcept {return moved;}
inline std::uint64_t const_moved_count() noexcept {return const_moved;}
inline std::uint64_t valued_count() noexcept {return valued;}
// @raii
class Holder {
 std::unique_ptr<Rows> rows;
public:
 explicit Holder(const Rows& input) noexcept : rows(std::make_unique<Rows>(input)) {++live;++created;++borrowed;}
 explicit Holder(Rows&& input) noexcept : rows(std::make_unique<Rows>(std::move(input))) {++live;++created;++moved;}
 explicit Holder(const Rows&& input) noexcept : rows(std::make_unique<Rows>(input)) {++live;++created;++const_moved;}
 Holder(Rows input, std::uint8_t) noexcept : rows(std::make_unique<Rows>(std::move(input))) {++live;++created;++valued;}
 Holder(const Holder&)=delete; Holder& operator=(const Holder&)=delete;
 Holder(Holder&& other) noexcept : rows(std::move(other.rows)) {}
 Holder& operator=(Holder&& other) noexcept {if(this!=&other){if(rows){--live;++released;}rows=std::move(other.rows);}return *this;}
 ~Holder() noexcept {if(rows){--live;++released;}}
 Rows copy() const & noexcept {return *rows;}
 const Rows& read() const & noexcept {return *rows;}
 Rows& reference() & noexcept {return *rows;}
 Rows&& rvalue() & noexcept {return std::move(*rows);}
 const Rows&& const_rvalue() const & noexcept {return std::move(*rows);}
 Rows&& finish() && noexcept {return std::move(*rows);}
 void replace_value(Rows input) & noexcept {*rows=std::move(input);}
 void replace_borrow(const Rows& input) & noexcept {*rows=input;}
 void replace_move(Rows&& input) & noexcept {*rows=std::move(input);}
 void replace_const(const Rows&& input) & noexcept {*rows=input;}
};
// @borrows(value)
inline const Rows& read(const Holder& value) noexcept {return value.read();}
// @borrows(value)
inline Rows&& take(Holder&& value) noexcept {return value.rvalue();}
// @borrows(input)
inline const Rows& echo(const Rows& input) noexcept {return input;}
// @borrows(input)
inline Rows&& echo_move(Rows&& input) noexcept {std::swap(input.at(0),input.at(1));return static_cast<Rows&&>(input);}
// @borrows(input)
inline const Rows&& echo_const(const Rows&& input) noexcept {return static_cast<const Rows&&>(input);}
inline Rows stored{};
inline void store(Rows input) noexcept {stored=std::move(input);}
inline void clear() noexcept {stored={};}
inline Rows& global_reference() noexcept {return stored;}
inline const Rows& global_read() noexcept {return stored;}
inline Rows&& global_move() noexcept {return std::move(stored);}
class Bridge {public: static const Rows&& global_const() noexcept {return std::move(stored);}};
inline Grid reverse(Grid input) noexcept {std::swap(input.at(0),input.at(1));return input;}
// @borrows(input)
inline Empty&& empty(Empty&& input) noexcept {return static_cast<Empty&&>(input);}
// Negative declarations are selected only for syntax validation, never executed.
inline void mutable_rows(Rows&) noexcept {}
inline void volatile_rows(const volatile Rows&) noexcept {}
inline std::array<std::string_view,2> views() noexcept {return {};}
inline Rows throwing(Rows input) {return input;}
}
// @spatial
// @initcheck
