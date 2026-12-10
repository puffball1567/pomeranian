// @koichiro
#include "variadics.hpp"
#include "dynamic_arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
void check_rest_declarations(const std::vector<Function>& functions, const std::string& entry) {
  for (const auto& fn : functions) {
    if (!fn.rest_parameter) continue;
    if ((!fn.named_function && !fn.module_arrow && !fn.local_arrow) || fn.name == entry || fn.public_export || fn.c_export ||
        fn.class_getter || fn.class_setter || fn.class_static_getter || !fn.foreign_cpp.empty())
      throw std::runtime_error("rest parameters require private source functions, source arrows, methods or constructors: " + fn.name);
    if (fn.parameters.empty() || fn.parameters.size() > 64 ||
        dynamic_array_element(fn.parameters.back().type).empty())
      throw std::runtime_error("rest parameter requires a final Array<T> parameter: " + fn.name);
  }
}

void pack_rest_arguments(Expression& call, const std::vector<Parameter>& parameters, std::size_t capture_count) {
  if (call.rest_packed) return;
  if (parameters.empty()) throw std::runtime_error("rest function has no parameters");
  const auto fixed = parameters.size() - 1;
  if (capture_count > fixed || call.arguments.size() < capture_count)
    throw std::runtime_error("rest call has an incomplete capture environment");
  if (call.arguments.size() < fixed) {
    for (const auto& argument : call.arguments)
      if (argument.kind == "argument-spread")
        throw std::runtime_error("spread may only supply rest arguments: " + call.text);
    for (std::size_t i = call.arguments.size(); i < fixed; ++i)
      if (parameters.at(i).default_value.kind.empty())
        throw std::runtime_error("missing fixed argument before rest parameter: " + call.text);
    call.text = default_adapter_name(call.text, call.arguments.size() - capture_count);
    return;
  }
  if (call.arguments.size() - fixed > 64)
    throw std::runtime_error("rest call exceeds 64 argument segments: " + call.text);
  std::vector<Expression> packed;
  for (std::size_t i = 0; i < fixed; ++i) {
    if (call.arguments.at(i).kind == "argument-spread")
      throw std::runtime_error("spread may only supply rest arguments: " + call.text);
    packed.push_back(std::move(call.arguments.at(i)));
  }
  Expression rest{"rest-array", "", {}};
  for (std::size_t i = fixed; i < call.arguments.size(); ++i) {
    auto argument = std::move(call.arguments.at(i));
    if (argument.kind == "argument-spread") argument.kind = "array-spread";
    rest.arguments.push_back(std::move(argument));
  }
  packed.push_back(std::move(rest));
  call.arguments = std::move(packed);
  call.rest_packed = true;
}
}

// @spatial
// @initcheck
