package cppfrontendtest

const nativeViewReferenceCPP = `
// @contract as_const { borrows: $1 }
#include <array>
#include <iostream>
static std::string copied_view(std::string_view value){if(value.empty())return {};return std::string(value.data(),value.size());}
// @moves(value)
static std::string finish_view(view_refs::Holder value){return copied_view(std::move(std::as_const(value)).finish());}
// @moves(value)
static std::string finish_mutable_view(view_refs::Holder value){return copied_view(std::move(value).finish_mutable());}
// @moves(value)
static std::string finish_const_view(view_refs::Holder value){return copied_view(std::move(std::as_const(value)).finish_const());}
// @moves(value)
static std::string take_view(view_refs::Holder value){return copied_view(view_refs::take(std::move(value)));}
struct ViewReferenceResult{std::array<std::string,25> values;std::array<std::uint64_t,6> state;};
static ViewReferenceResult view_reference(const std::string& x,const std::string& y){using namespace view_refs;reset();ViewReferenceResult out{};
 {const auto joined=x+y;Holder a(static_cast<const View&>(View(x))),b{View(y)},c(static_cast<const View&&>(View(joined)));
 const auto read=copied_view(std::as_const(a).read()),reference=copied_view(a.reference()),rvalue=copied_view(a.rvalue()),constRvalue=copied_view(std::as_const(a).const_rvalue());
 a.write(std::string(y));const auto after=copied_view(std::as_const(a).read());const auto finished=finish_view(std::move(a)),mutableFinished=finish_mutable_view(std::move(b)),constFinished=finish_const_view(std::move(c));
 Holder d(static_cast<const View&>(View(x)));const auto freeRead=copied_view(view_refs::read(std::as_const(d))),freeTake=take_view(std::move(d));
 const auto eb=copied_view(echo(static_cast<const View&>(View(x)))),em=copied_view(echo(View(x))),ec=copied_view(echo(static_cast<const View&&>(View(y)))),el=copied_view(lvalue(View(joined))),shifted=copied_view(shift(View(x)));
 store(std::string(joined));const auto g1=copied_view(global_reference()),g2=copied_view(global_read()),g3=copied_view(global_move()),g4=copied_view(Bridge::global_const());clear();
 const auto e1=copied_view(empty_reference()),e2=copied_view(empty_read()),e3=copied_view(empty_move()),e4=copied_view(empty_const());
 out.values={read,reference,rvalue,constRvalue,after,finished,mutableFinished,constFinished,freeRead,freeTake,eb,em,ec,el,shifted,g1,g2,g3,g4,e1,e2,e3,e4,x,y};}
 out.state={live_count(),created_count(),released_count(),borrowed_count(),moved_count(),const_moved_count()};return out;
}
` + nativeStringValueCodecCPP
