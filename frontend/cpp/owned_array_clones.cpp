// @koichiro
#include "owned_array_clones.hpp"
#include "owned_arrays.hpp"
#include <stdexcept>
namespace source_frontend {
bool owned_array_clone_operation(const std::string& kind) {
 return kind == "dynamic-box-clone" || kind == "dynamic-box-clone-range" || kind == "dynamic-box-to-values";
}
void check_owned_array_clone(Expression& value) {
 const auto count = value.arguments.size();
 const bool range = value.kind == "dynamic-box-clone-range";
 if (!value.type_arguments.empty() || (range ? count < 2 || count > 3 : count != 1))
  throw std::runtime_error("array Box clone argument count or type arguments mismatch");
 const auto payload = owned_array_payload(value.arguments.at(0).type);
 if (payload.empty()) throw std::runtime_error("array Box clone requires Array<Box<T>>");
 for (std::size_t i = 1; i < count; ++i)
  if (value.arguments.at(i).type != "i64") throw std::runtime_error("array Box cloneRange positions must be int64");
 value.type = value.kind == "dynamic-box-to-values" ? "dynamic:" + payload : value.arguments.at(0).type;
 value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
