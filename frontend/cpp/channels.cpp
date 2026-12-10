// @koichiro
#include "channels.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include "arrays.hpp"
#include "copied_data.hpp"
#include "shared_atomics.hpp"
#include <stdexcept>

namespace source_frontend {
std::string channel_element(const std::string& type) {
  return type.rfind("channel:",0)==0 ? type.substr(8) : "";
}
std::string channel_type(const std::string& element) {
  if(!copied_data_type(element))
    throw std::runtime_error("Channel requires concrete scalar, fixed-array or record data without embedded handles");
  return "channel:"+element;
}
void check_channel(Expression& value) {
  if(!value.type_arguments.empty()) throw std::runtime_error("channel operations do not take type arguments");
  if(value.kind=="channel-new") {
    if(value.arguments.size()!=1 || value.arguments.at(0).type!="i64") throw std::runtime_error("new Channel<T> requires one int64 capacity");
    value.type=channel_type(channel_element(value.text));
  } else {
    const auto count=value.kind=="channel-send" ? 2U : 1U;
    if(value.arguments.size()!=count) throw std::runtime_error("channel operation argument count mismatch");
    const auto element=channel_element(value.arguments.at(0).type);
    if(element.empty()) throw std::runtime_error("channel operation requires a Channel handle");
    if(count==2 && value.arguments.at(1).type!=element) throw std::runtime_error("channel payload type mismatch");
    value.type=value.kind=="channel-receive" ? record_type({{"ok","bool"},{"value",element}}) : "bool";
  }
  value.text.clear();
}
namespace {
bool uses_type(const std::string& type) {
  if (!channel_element(type).empty() || !shared_atomic_element(type).empty()) return true;
  if(!array_element(type).empty()) return uses_type(array_element(type));
  if(record_type_name(type)) for(const auto& field:record_fields(type)) if(uses_type(field.second)) return true;
  if(is_function_type(type)) {
    const auto shape=function_shape(type);
    if(uses_type(shape.result)) return true;
    for(const auto& p:shape.parameters) if(uses_type(p)) return true;
  }
  return false;
}
bool uses_expression(const Expression& e) {
  if(uses_type(e.type)) return true;
  for(const auto& a:e.arguments) if(uses_expression(a)) return true;
  return false;
}
bool uses_body(const std::vector<Statement>& body) {
  for(const auto& s:body) {
    if(uses_type(s.type) || uses_expression(s.value) || uses_expression(s.index) || uses_body(s.body) || uses_body(s.alternative)) return true;
    for(const auto& i:s.indices) if(uses_expression(i)) return true;
    for(const auto& p:s.path) if(uses_expression(p.index)) return true;
    for(const auto& c:s.cases) if(uses_expression(c.value) || uses_body(c.body)) return true;
  }
  return false;
}
}
bool functions_use_synchronized_storage(const std::vector<Function>& functions) {
  for(const auto& f:functions) {
    if(uses_type(f.result_type) || uses_body(f.body)) return true;
    for(const auto& p:f.parameters) if(uses_type(p.type) || uses_expression(p.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
