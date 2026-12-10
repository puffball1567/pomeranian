// @koichiro
#include "class_getters.hpp"
#include "classes.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool lower_class_getter_read(Expression& access, const checking::Signatures& signatures) {
  if (access.kind != "record-field" || access.arguments.size() != 1 ||
      !class_type_name(access.arguments.front().type)) return false;
  for (const auto& [target, signature] : signatures) {
    if (!signature.class_getter || signature.value_method_name != access.text ||
        signature.parameters.empty() || signature.parameters.front().type != access.arguments.front().type) continue;
    if (signature.parameters.size() != 1 || signature.result == "void")
      throw std::runtime_error("class getter requires a value result and no explicit parameters");
    if (!access.type_arguments.empty()) throw std::runtime_error("class getters do not accept type arguments");
    Expression receiver{"checked-value", "", {}, access.arguments.front().type};
    receiver.arguments.push_back(std::move(access.arguments.front()));
    access = Expression{"call", target, {std::move(receiver)}, signature.result};
    return true;
  }
  return false;
}
}

// @spatial
// @initcheck
