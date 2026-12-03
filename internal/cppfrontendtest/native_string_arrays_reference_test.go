package cppfrontendtest

const nativeStringArrayReferenceCPP = `
// @contract as_const { borrows: $1 }
#include <iostream>
#include <array>
#include <stdexcept>
static string_arrays::Rows copy_rows(const string_arrays::Rows& input){return input;}
struct StringArrayResult {std::array<string_arrays::Rows,25> values;std::array<std::uint64_t,7> state;};
// @moves(value)
static string_arrays::Rows finish_rows(string_arrays::Holder value){const auto& result=std::move(value).finish();return result;}
// @moves(value)
static string_arrays::Rows take_rows(string_arrays::Holder value){const auto& result=string_arrays::take(std::move(value));return result;}
static StringArrayResult string_array_reference(const std::string& x,const std::string& y){
 using namespace string_arrays;reset();StringArrayResult out{};
 {const Rows input{x,y},reverse{y,x};auto moved=reverse,constant=input,valued=input;
 Holder a(static_cast<const Rows&>(input)),b(std::move(moved)),c(static_cast<const Rows&&>(std::move(constant))),d(valued,std::uint8_t{0});
 if(std::as_const(b).read()!=reverse||std::as_const(c).read()!=input)throw std::runtime_error("constructor mismatch");
 const Rows read=std::as_const(a).read(),reference=a.reference(),rvalue=copy_rows(a.rvalue()),constRvalue=copy_rows(std::as_const(a).const_rvalue()),copy=std::as_const(a).copy(),afterRvalue=std::as_const(a).read();
 a.replace_value(reverse);const Rows afterValue=std::as_const(a).read();
 a.replace_borrow(input);const Rows afterBorrow=std::as_const(a).read();
 auto replacement=reverse;a.replace_move(std::move(replacement));const Rows afterMove=std::as_const(a).read();
 const auto constReplacement=input;a.replace_const(std::move(constReplacement));const Rows afterConst=std::as_const(a).read();
 const auto finished=finish_rows(std::move(a));const Rows freeRead=string_arrays::read(d);const auto freeTake=take_rows(std::move(d));
 auto echoInput=input;const auto constEcho=reverse;const Rows eb=echo(input),em=echo_move(std::move(echoInput)),ec=echo_const(std::move(constEcho));
 store(input);const Rows g1=global_reference(),g2=global_read(),g3=copy_rows(global_move()),g4=copy_rows(Bridge::global_const()),afterGlobal=global_read();clear();
 const auto nested=string_arrays::reverse(Grid{input,reverse});Empty emptyInput{};const auto returned=empty(std::move(emptyInput));if(!returned.empty())throw std::runtime_error("empty array mismatch");
 out.values={read,reference,rvalue,constRvalue,copy,afterRvalue,afterValue,afterBorrow,afterMove,afterConst,finished,freeRead,freeTake,eb,em,ec,g1,g2,g3,g4,afterGlobal,nested.at(0),nested.at(1),input,reverse};}
 out.state={live_count(),created_count(),released_count(),borrowed_count(),moved_count(),const_moved_count(),valued_count()};return out;
}
` + nativeStringValueCodecCPP
