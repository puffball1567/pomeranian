// @koichiro
#include "native_enum_flags.hpp"
#include "native_enums.hpp"
#include <map>
#include <stdexcept>
namespace source_frontend {
std::string native_enum_flag_builtin(const std::string& name) {
 static const std::map<std::string,std::string> operations = {
  {"enumOr","enum-or"},{"enumAnd","enum-and"},{"enumXor","enum-xor"},
  {"enumNot","enum-not"},{"enumWithout","enum-without"},
  {"enumHasAll","enum-has-all"},{"enumHasAny","enum-has-any"}
 };
 const auto found=operations.find(name);
 return found==operations.end()?std::string{}:found->second;
}
bool native_enum_flag_operation(const std::string& kind) {
 return kind=="enum-or"||kind=="enum-and"||kind=="enum-xor"||kind=="enum-not"||
  kind=="enum-without"||kind=="enum-has-all"||kind=="enum-has-any";
}
void check_native_enum_flags(Expression& value) {
 const bool unary=value.kind=="enum-not";
 if (!value.type_arguments.empty()||value.arguments.size()!=(unary?1u:2u))
  throw std::runtime_error("enum flags require matching arity without type arguments");
 const auto type=value.arguments.at(0).type;
 if (!native_enum_type(type)) throw std::runtime_error("enum flags require a concrete native scoped enum");
 if (!unary&&value.arguments.at(1).type!=type)
  throw std::runtime_error("enum flag operands must have the same nominal enum identity");
 value.type=value.kind=="enum-has-all"||value.kind=="enum-has-any"?"bool":type;
 value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
