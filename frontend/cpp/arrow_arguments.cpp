// @koichiro
#include "arrow_arguments.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "function_types.hpp"
#include "generic_records.hpp"
#include "owned_array_callbacks.hpp"
#include "owned_arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
namespace {
void apply_context(Signature& signature, const FunctionShape& shape) {
  const auto captures = signature.captures.size();
  if (signature.parameters.size() - captures != shape.parameters.size())
    throw std::runtime_error("arrow parameter count does not match its callback context");
  for (std::size_t i = 0; i < shape.parameters.size(); ++i) {
    const auto& type = shape.parameters.at(i);
    const auto& parameter = signature.parameters.at(captures + i);
    if (type.empty() || (!parameter.type.empty() && parameter.type != type))
      throw std::runtime_error("arrow parameter type does not match its callback context: " + parameter.name);
    if (!signature.type_parameters.empty() && !supported_generic_signature_type(type))
      throw std::runtime_error("contextual arrow parameter requires a supported generic signature type");
  }
  for (std::size_t i = 0; i < shape.parameters.size(); ++i)
    signature.parameters.at(captures + i).type = shape.parameters.at(i);
  signature.contextual_arrow_result = shape.result;
}
}

bool has_inferred_arrow(const Expression& reference, const Signatures& signatures) {
  return reference.kind == "local-function-ref" && signatures.at(reference.text).inferred_arrow.has_value();
}

bool has_contextual_arrow_parameters(const Expression& reference, const Signatures& signatures) {
  if (reference.kind != "local-function-ref") return false;
  const auto& signature = signatures.at(reference.text);
  return signature.inferred_arrow && signature.inferred_arrow->get().contextual_arrow_parameters;
}

void supply_arrow_context(const Expression& reference, const std::string& expected, Signatures& signatures) {
  if (reference.kind != "local-function-ref") return;
  auto& signature = signatures.at(reference.text);
  if (!signature.inferred_arrow) return;
  if (is_function_type(expected)) {
    apply_context(signature, function_shape(expected));
  } else if (signature.inferred_arrow->get().contextual_arrow_parameters) {
    throw std::runtime_error("arrow parameters need a known callback type or explicit annotations");
  }
}

void supply_arrow_context(const Expression& reference, const FunctionShape& shape, Signatures& signatures) {
  if (has_contextual_arrow_parameters(reference, signatures)) apply_context(signatures.at(reference.text), shape);
}

void supply_invoked_arrow_context(Expression& call, const std::string& expected, Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check) {
  const auto& callee = call.arguments.front();
  if (callee.kind != "local-function-ref") return;
  auto& signature = signatures.at(callee.text);
  if (!signature.inferred_arrow) return;
  const auto& arrow = signature.inferred_arrow->get();
  if (call.kind == "indirect-call" && expected != "void" && arrow.result_type.empty())
    signature.contextual_arrow_result = expected;
  if (!arrow.contextual_arrow_parameters) return;

  const auto captures = signature.captures.size();
  const auto fixed = signature.parameters.size() - captures - (signature.rest_parameter ? 1 : 0);
  const auto supplied = call.arguments.size() - 1;
  if (supplied < fixed || (!signature.rest_parameter && supplied != fixed))
    throw std::runtime_error("immediately invoked arrow argument count mismatch");

  FunctionShape shape;
  shape.result = signature.contextual_arrow_result;
  for (std::size_t i = 0; i < fixed; ++i) {
    auto& argument = call.arguments.at(i + 1);
    if (argument.kind == "argument-spread")
      throw std::runtime_error("spread may only supply rest arguments");
    check(argument, signature.parameters.at(captures + i).type);
    if (argument.type == "void") throw std::runtime_error("void call cannot be used as an argument or operand");
    shape.parameters.push_back(argument.type);
    // Keep the checked operand at its original runtime position. Capture and
    // rest lowering still use the ordinary immediate-call path.
    Expression checked{"checked-value", "", {}, argument.type};
    checked.arguments.push_back(std::move(argument));
    argument = std::move(checked);
  }
  if (signature.rest_parameter) shape.parameters.push_back(signature.parameters.back().type);
  apply_context(signature, shape);
}

void supply_array_arrow_context(Expression& call, const std::string& expected, Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check) {
  const auto arity = array_algorithm_arity(call.kind);
  if (call.arguments.size() != arity) throw std::runtime_error("array algorithm argument count mismatch");
  auto& signature = signatures.at(call.arguments.at(1).text);
  if (!signature.inferred_arrow) return;
  const auto& source = call.arguments.at(0).type;
  const auto dynamic_element = dynamic_array_element(source);
  auto element = owned_array_callback_operation(call.kind) ? owned_array_payload(source) : dynamic_element;
  if (element.empty()) element = array_element(source);

  FunctionShape shape;
  const bool reduce = call.kind == "array-reduce" || call.kind == "array-reduceRight" ||
      call.kind == "dynamic-box-reduce" || call.kind == "dynamic-box-reduce-right";
  const auto captures = signature.captures.size();
  const auto parameters = signature.parameters.size() - captures;
  signature.infer_flat_map_element = expected.empty() &&
      (call.kind == "array-flatMap" || call.kind == "dynamic-box-flat-map");
  if (call.kind == "array-map")
    shape.result = dynamic_element.empty() ? array_element(expected) : dynamic_array_element(expected);
  else if (call.kind == "dynamic-box-map") shape.result = dynamic_array_element(expected);
  else if (call.kind == "array-flatMap" && dynamic_element.empty()) {
    if (fixed_flat_map_owning_context(source, expected)) {
      signature.contextual_flat_map_destination = expected;
      signature.contextual_flat_map_owning_fallback = true;
    }
    else if (!dynamic_array_element(expected).empty()) shape.result = expected;
    else {
      shape.result = fixed_flat_map_chunk_context(source, expected);
      if (shape.result.empty()) signature.contextual_flat_map_destination = expected;
    }
  } else if (call.kind == "array-flatMap" || call.kind == "dynamic-box-flat-map") {
    if (!dynamic_array_element(expected).empty()) signature.contextual_flat_map_destination = expected;
  } else if (call.kind == "dynamic-box-transform") shape.result = element;
  else if (call.kind == "array-forEach" || call.kind == "dynamic-box-for-each") shape.result = "void";
  if (!signature.inferred_arrow->get().contextual_arrow_parameters) {
    // An annotated accumulator already supplies the fold's result type. The
    // ordinary call checker validates its seed at the original operand slot.
    if (reduce && parameters != 0) shape.result = signature.parameters.at(captures).type;
    signature.contextual_arrow_result = std::move(shape.result);
    return;
  }

  if (element.empty()) throw std::runtime_error("arrow parameters need a typed array element");
  const bool compare = call.kind == "array-toSorted" || call.kind == "dynamic-box-sort";
  const std::size_t required = reduce || compare ? 2 : 1;
  if (parameters != required && (compare || parameters != required + 1))
    throw std::runtime_error("arrow parameter count does not match its array callback");
  if (reduce) {
    auto& seed = call.arguments.at(2);
    check(seed, signature.parameters.at(captures).type);
    shape.parameters.push_back(seed.type);
    shape.result = seed.type;
    seed = Expression{"checked-value", "", {std::move(seed)}};
  }
  shape.parameters.push_back(element);
  if (compare) shape.parameters.push_back(element);
  if (parameters == required + 1) shape.parameters.push_back("i64");
  apply_context(signature, shape);
}
}

// @spatial
// @initcheck
