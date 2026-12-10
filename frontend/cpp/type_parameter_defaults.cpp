// @koichiro
#include "type_parameter_defaults.hpp"
#include "generic_types.hpp"
#include "generic_records.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "function_types.hpp"
#include "records.hpp"
#include "maps.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "owned_values.hpp"
#include "native_enums.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool default_value_type(const std::string& type, const std::set<std::string>* earlier) {
  const auto parameter = generic_parameter_name(type);
  if (!parameter.empty()) return !earlier || earlier->count(parameter);
  if (type == "bool" || type == "string" || numeric_type(type) || complex_type(type) || native_enum_type(type)) return true;
  const auto fixed = array_element(type);
  if (!fixed.empty()) return default_value_type(fixed, earlier);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return default_value_type(dynamic, earlier);
  if (record_type_name(type)) {
    if (type.rfind("record:", 0) != 0 || owned_record_type(type)) return false;
    if (!supported_generic_signature_type(type)) return false;
    for (const auto& field : record_fields(type)) if (!default_value_type(field.second, earlier)) return false;
    return true;
  }
  if (is_function_type(type)) {
    if (!supported_generic_signature_type(type)) return false;
    const auto shape = function_shape(type);
    for (const auto& p : shape.parameters) if (!default_value_type(p, earlier)) return false;
    return shape.result == "void" || default_value_type(shape.result, earlier);
  }
  return !map_shape(type).first.empty();
}
std::string default_argument(const checking::Signature& signature, std::size_t i,
    const std::vector<std::string>& arguments) {
  if (signature.type_parameter_defaults.empty()) return {};
  const auto& type = signature.type_parameter_defaults.at(i);
  if (type.empty()) return {};
  if (!generic_type_arguments_available(type, signature, arguments)) return {};
  const auto value = specialize_type(type, signature, arguments);
  if (!default_value_type(value, nullptr)) throw std::runtime_error("default type argument requires a supported copyable value");
  return value;
}
}
void check_type_parameter_defaults(const checking::Signature& signature) {
  if (signature.type_parameter_defaults.empty()) return;
  if (signature.type_parameter_defaults.size() != signature.type_parameters.size())
    throw std::runtime_error("invalid type parameter default metadata");
  std::set<std::string> earlier;
  bool defaulted = false;
  for (std::size_t i = 0; i < signature.type_parameters.size(); ++i) {
    const auto& type = signature.type_parameter_defaults.at(i);
    if (type.empty()) {
      if (defaulted) throw std::runtime_error("required type parameter follows a defaulted parameter");
    } else {
      defaulted = true;
      if (!default_value_type(type, &earlier))
        throw std::runtime_error("type parameter defaults require copyable values and may reference only earlier type parameters");
      if (!satisfies_generic_constraint(type, signature.type_parameter_constraints.at(i)))
        throw std::runtime_error("type parameter default violates its constraint");
    }
    earlier.insert(signature.type_parameters.at(i));
  }
}
std::vector<std::string> resolve_generic_arguments(const checking::Signature& signature,
    const std::vector<std::string>& supplied, const std::map<std::string, std::string>& inferred,
    bool allow_missing) {
  if (supplied.size() > signature.type_parameters.size()) throw std::runtime_error("generic type argument count mismatch");
  std::vector<std::string> arguments(signature.type_parameters.size());
  for (std::size_t i = 0; i < arguments.size(); ++i) {
    const auto evidence = inferred.find(signature.type_parameters.at(i));
    auto& type = arguments.at(i);
    type = i < supplied.size() ? supplied.at(i) : evidence != inferred.end() ? evidence->second : default_argument(signature, i, arguments);
    if (type.empty()) {
      if (allow_missing) continue;
      throw std::runtime_error("generic type argument cannot be inferred and has no default: " + signature.type_parameters.at(i));
    }
    if (!satisfies_generic_constraint(type, signature.type_parameter_constraints.at(i)))
      throw std::runtime_error("generic type argument does not satisfy its constraint");
  }
  return arguments;
}
std::vector<std::string> resolve_generic_prefix(const checking::Signature& signature,
    const std::vector<std::string>& supplied) {
  if (supplied.empty()) return {};
  if (supplied.size() >= signature.type_parameters.size())
    return resolve_generic_arguments(signature, supplied);
  const auto selected = resolve_generic_arguments(signature, supplied, {}, true);
  // Fully determined explicit/default calls keep their established types.
  // An incomplete prefix remains available for ordinary operand deduction.
  for (const auto& type : selected) if (type.empty()) return supplied;
  return selected;
}
bool empty_rest_arguments(const Expression& value) {
  if (value.kind != "rest-array") return false;
  for (const auto& argument : value.arguments)
    if (argument.kind != "array-spread" || argument.arguments.size() != 1 ||
        argument.arguments.front().kind != "array-new" || !argument.arguments.front().arguments.empty()) return false;
  return true;
}
}

// @spatial
// @initcheck
