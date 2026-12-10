// @koichiro
#include "native_enums.hpp"
#include "native_objects.hpp"
#include "function_types.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
std::string native_enum_type(const std::string& header,const std::string& symbol,const std::string& underlying) {
  // Share the header/qualified-identifier checks with native object identities.
  native_object_type(header,symbol);
  if (!integer_type(underlying) || integer_parameter_type(underlying)) throw std::runtime_error("CppEnum requires a fixed-width underlying integer type");
  return "cpp-enum:{\"header\":"+json_string(header)+",\"symbol\":"+json_string(symbol)+",\"underlying\":"+json_string(underlying)+"}";
}
bool native_enum_type(const std::string& type) {return type.rfind("cpp-enum:",0)==0;}
std::string native_enum_underlying(const std::string& type) {
  if (!native_enum_type(type)) return "";
  const std::string marker=",\"underlying\":\"";
  const auto at=type.rfind(marker);
  if (at==std::string::npos||type.size()<at+marker.size()+3) throw std::runtime_error("invalid native enum encoding");
  const auto start=at+marker.size();
  const auto end=type.find('"',start);
  if (end==std::string::npos) throw std::runtime_error("invalid native enum underlying type");
  return type.substr(start,end-start);
}
void check_native_enum(Expression& e) {
  if (e.arguments.size()!=1||!e.type_arguments.empty()) throw std::runtime_error("native enum conversion requires one argument");
  if (e.kind=="enum-value") {
    const auto underlying=native_enum_underlying(e.arguments.at(0).type);
    if (underlying.empty()) throw std::runtime_error("enumValue requires a CppEnum value");
    e.type=underlying;
  } else {
    const auto underlying=native_enum_underlying(e.type);
    if (underlying.empty()||e.arguments.at(0).type!=underlying) throw std::runtime_error("enumFromValue requires its exact underlying integer type");
  }
  e.text.clear();
}
namespace {
bool uses_enum(const Expression& e) {
  if (e.type.find("cpp-enum:")!=std::string::npos) return true;
  if ((e.kind=="layout-size"||e.kind=="layout-align"||e.kind=="layout-offset")&&e.text.find("cpp-enum:")!=std::string::npos) return true;
  for (const auto& t:e.type_arguments) if(t.find("cpp-enum:")!=std::string::npos) return true;
  for (const auto& a:e.arguments) if(uses_enum(a)) return true;
  return false;
}
bool uses_enum(const std::vector<Statement>& body) {
  for(const auto& s:body) {
    if(s.type.find("cpp-enum:")!=std::string::npos||uses_enum(s.value)||uses_enum(s.index)||uses_enum(s.body)||uses_enum(s.alternative))return true;
    for(const auto& i:s.indices)if(uses_enum(i))return true;
    for(const auto& p:s.path)if(uses_enum(p.index))return true;
    for(const auto& c:s.cases)if(uses_enum(c.value)||uses_enum(c.body))return true;
  }
  return false;
}
}
bool functions_use_native_enums(const std::vector<Function>& functions) {
  for(const auto& f:functions) {
    if(f.result_type.find("cpp-enum:")!=std::string::npos||uses_enum(f.body))return true;
    for(const auto& p:f.parameters)if(p.type.find("cpp-enum:")!=std::string::npos||uses_enum(p.default_value))return true;
  }
  return false;
}
}
// @spatial
// @initcheck
// @koichiro
