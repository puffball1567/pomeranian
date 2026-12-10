// @koichiro
#include "generic_types.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "native_enums.hpp"
#include <stdexcept>
namespace source_frontend {
using checking::Signature;
std::string generic_parameter_type(const std::string& name, const std::string& constraint) {
  const auto prefix = constraint == "any" ? "parameter:" :
      constraint == "integer" ? "parameter-integer:" :
      constraint == "signedInteger" ? "parameter-signed-integer:" :
      constraint == "unsignedInteger" ? "parameter-unsigned-integer:" :
      constraint == "number" ? "parameter-number:" :
      constraint == "floating" ? "parameter-floating:" :
      constraint == "ordered" ? "parameter-ordered:" :
      constraint == "comparable" ? "parameter-comparable:" : "";
  if (prefix[0] == '\0') throw std::runtime_error("unsupported generic parameter constraint");
  return prefix + name;
}

std::string generic_parameter_name(const std::string& type) {
  for (const auto& prefix : {"parameter:", "parameter-integer:", "parameter-signed-integer:",
      "parameter-unsigned-integer:", "parameter-comparable:", "parameter-ordered:",
      "parameter-number:", "parameter-floating:"})
    if (type.rfind(prefix, 0) == 0) return type.substr(std::string(prefix).size());
  return {};
}
bool generic_type_arguments_available(const std::string& type, const Signature& signature,
    const std::vector<std::string>& arguments) {
  const auto name = generic_parameter_name(type);
  if (!name.empty()) {
    for (std::size_t i = 0; i < signature.type_parameters.size(); ++i)
      if (name == signature.type_parameters.at(i)) return !arguments.at(i).empty();
    return true;
  }
  const auto fixed = array_element(type);
  if (!fixed.empty()) return generic_type_arguments_available(fixed, signature, arguments);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return generic_type_arguments_available(dynamic, signature, arguments);
  const auto map = map_shape(type);
  if (!map.first.empty()) return generic_type_arguments_available(map.first, signature, arguments) && generic_type_arguments_available(map.second, signature, arguments);
  if (type.rfind("record:", 0) == 0) {
    for (const auto& field : record_fields(type))
      if (!generic_type_arguments_available(field.second, signature, arguments)) return false;
  }
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& p : shape.parameters)
      if (!generic_type_arguments_available(p, signature, arguments)) return false;
    return generic_type_arguments_available(shape.result, signature, arguments);
  }
  return true;
}
std::string specialize_type(const std::string& type, const Signature& signature,
                            const std::vector<std::string>& arguments) {
  const auto name = generic_parameter_name(type);
  for (std::size_t i = 0; i < signature.type_parameters.size(); ++i)
    if (name == signature.type_parameters.at(i)) return arguments.at(i);
  if (type.rfind("array:", 0) == 0) {
    const auto separator = type.find(':', 6);
    if (separator != std::string::npos)
      return type.substr(0, separator + 1) + specialize_type(type.substr(separator + 1), signature, arguments);
  }
  if (type.rfind("dynamic:", 0) == 0)
    return "dynamic:" + specialize_type(type.substr(8), signature, arguments);
  const auto map = map_shape(type);
  if (!map.first.empty()) return map_type(specialize_type(map.first, signature, arguments), specialize_type(map.second, signature, arguments));
  if (type.rfind("record:", 0) == 0) {
    auto fields = record_fields(type);
    for (auto& field : fields) field.second = specialize_type(field.second, signature, arguments);
    return record_type(std::move(fields));
  }
  if (is_function_type(type)) {
    auto shape = function_shape(type);
    for (auto& parameter : shape.parameters) parameter = specialize_type(parameter, signature, arguments);
    return function_type(shape.parameters, specialize_type(shape.result, signature, arguments));
  }
  return type;
}
bool infer_type_parameters(const std::string& formal, const std::string& actual,
                           std::map<std::string, std::string>& inferred) {
  const auto map = map_shape(formal);
  if (!map.first.empty()) {
    const auto other = map_shape(actual);
    if (other.first.empty()) return false;
    const bool key_matches = generic_parameter_name(map.first).empty() ? map.first == other.first :
        infer_type_parameters(map.first, other.first, inferred);
    return key_matches && infer_type_parameters(map.second, other.second, inferred);
  }
  if (is_function_type(formal)) {
    if (!is_function_type(actual)) return false;
    const auto left = function_shape(formal), right = function_shape(actual);
    if (left.parameters.size() != right.parameters.size()) return false;
    for (std::size_t i = 0; i < left.parameters.size(); ++i)
      if (!infer_type_parameters(left.parameters.at(i), right.parameters.at(i), inferred)) return false;
    return infer_type_parameters(left.result, right.result, inferred);
  }
  if (formal.rfind("record:", 0) == 0) {
    if (actual.rfind("record:", 0) != 0) return false;
    const auto left = record_fields(formal), right = record_fields(actual);
    if (left.size() != right.size()) return false;
    for (std::size_t i = 0; i < left.size(); ++i)
      if (left.at(i).first != right.at(i).first ||
          !infer_type_parameters(left.at(i).second, right.at(i).second, inferred)) return false;
    return true;
  }
  if (formal.rfind("dynamic:", 0) == 0) {
    if (actual.rfind("dynamic:", 0) != 0) return true;
    return infer_type_parameters(formal.substr(8), actual.substr(8), inferred);
  }
  const auto separator = formal.rfind("array:", 0) == 0 ? formal.find(':', 6) : std::string::npos;
  if (separator != std::string::npos) {
    if (actual.rfind("array:", 0) != 0) return true;
    const auto actual_separator = actual.find(':', 6);
    if (actual_separator == std::string::npos || formal.substr(0, separator) != actual.substr(0, actual_separator)) return true;
    return infer_type_parameters(formal.substr(separator + 1), actual.substr(actual_separator + 1), inferred);
  }
  const auto parameter = generic_parameter_name(formal);
  if (parameter.empty()) return true;
  const auto inserted = inferred.emplace(parameter, actual);
  return inserted.second || inserted.first->second == actual;
}
bool satisfies_generic_constraint(const std::string& type, const std::string& constraint) {
  if (constraint == "integer") return integer_type(type);
  if (constraint == "signedInteger") return signed_integer_type(type);
  if (constraint == "unsignedInteger") return unsigned_integer_type(type);
  const bool floating_parameter = type.rfind("parameter-floating:", 0) == 0;
  const bool number_parameter = type.rfind("parameter-number:", 0) == 0 || floating_parameter;
  if (constraint == "floating") return floating_type(type) || floating_parameter;
  if (constraint == "number") return integer_type(type) || floating_type(type) || number_parameter;
  if (constraint == "ordered") return native_enum_type(type) || integer_type(type) || floating_type(type) || type == "string" || number_parameter || type.rfind("parameter-ordered:", 0) == 0;
  if (constraint != "comparable") return constraint == "any";
  if (number_parameter || integer_parameter_type(type) || type.rfind("parameter-comparable:", 0) == 0 || type.rfind("parameter-ordered:", 0) == 0)
    return true;
  if (type.rfind("array:", 0) == 0) return satisfies_generic_constraint(type.substr(type.find(':', 6) + 1), constraint);
  if (type.rfind("record:", 0) == 0) {
    for (const auto& field : record_fields(type)) if (!satisfies_generic_constraint(field.second, constraint)) return false;
    return true;
  }
  // Owning byte strings and their comparable value aggregates use ordinary
  // typed equality, with no JavaScript coercion or shared-storage identity.
  return comparable_value_type(type);
}
}

// @spatial
// @initcheck
