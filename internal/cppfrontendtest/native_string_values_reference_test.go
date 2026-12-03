package cppfrontendtest

const nativeStringValueCPP = `
// @contract as_const { borrows: $1 }
#include <array>
#include <iostream>
// @moves(value)
static std::string copy_finished(native_strings::Text value){const auto& text=std::move(std::as_const(value)).finish();return std::string(text);}
// @moves(value)
static std::string copy_mutable(native_strings::Text value){const auto& text=std::move(value).finish_mutable();return std::string(text);}
// @moves(value)
static std::string copy_const(native_strings::Text value){const auto& text=std::move(std::as_const(value)).finish_const();return std::string(text);}
// @moves(value)
static std::string copy_free(native_strings::Text value){return std::string(native_strings::take(std::move(value)));}
struct StringReferenceResult{std::array<std::string,17> values;std::array<std::uint64_t,1> flags;std::array<std::uint64_t,3> state;};
static StringReferenceResult native_string_reference(const std::string& x,const std::string& y){
 using namespace native_strings;reset();StringReferenceResult out{};
 {Text a(x);const auto copied=std::as_const(a).copy();const auto read=std::as_const(a).read();const auto mutable_text=a.reference();
 const auto rvalue=std::string(static_cast<const std::string&>(a.rvalue()));const auto const_rvalue=std::string(std::as_const(a).const_rvalue());const auto unchanged=std::as_const(a).read();
 const auto view=std::string(std::as_const(a).view());const auto empty=std::string{};
 a.write(y);const auto after=native_strings::read(std::as_const(a));const auto appended=std::string(native_strings::append(a,x));const auto rechecked=std::as_const(a).read();const auto equal=std::as_const(a).equal(y+x);
 Text b(x);const auto consumed=copy_finished(std::move(b));Text c(y);const auto moved=copy_mutable(std::move(c));Text d(x+y);const auto const_moved=copy_const(std::move(d));
 Text e{std::string_view(y)};const auto view_constructed=std::string(std::as_const(e).view());e.write_view(x);const auto view_changed=std::as_const(e).copy();Text f=Text::create(x);const auto static_value=copy_free(std::move(f));
 out.values={copied,read,mutable_text,rvalue,const_rvalue,unchanged,view,empty,after,appended,rechecked,consumed,moved,const_moved,view_constructed,view_changed,static_value};out.flags={equal?UINT64_C(1):UINT64_C(0)};}
 out.state={live_count(),created_count(),released_count()};return out;
}
` + nativeStringValueCodecCPP
