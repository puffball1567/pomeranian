// @koichiro
#include "source_errors.hpp"
#include "owned_values.hpp"
#include "scalar_types.hpp"
#include <map>
#include <stdexcept>

namespace source_frontend {
namespace {
bool uses_errors(const std::vector<Statement>& body) {
  for (const auto& s : body) {
    if (s.kind == "throw" || s.kind == "try") return true;
    if (uses_errors(s.body) || uses_errors(s.alternative)) return true;
    for (const auto& c : s.cases) if (uses_errors(c.body)) return true;
  }
  return false;
}
bool expression_escapes(const Expression& e, const std::map<std::string, bool>& effects) {
  const auto found = effects.find(e.text);
  if (e.kind == "call" && found != effects.end() && found->second) return true;
  for (const auto& a : e.arguments) if (expression_escapes(a, effects)) return true;
  return false;
}
bool escapes(const std::vector<Statement>& body, const std::map<std::string, bool>& effects) {
  for (const auto& s : body) {
    if (s.kind == "throw") return true;
    if (s.kind == "try") {
      if (escapes(s.alternative, effects)) return true;
      continue;
    }
    if (expression_escapes(s.value, effects) || expression_escapes(s.index, effects)) return true;
    for (const auto& i : s.indices) if (expression_escapes(i, effects)) return true;
    for (const auto& p : s.path) if (expression_escapes(p.index, effects)) return true;
    if (escapes(s.body, effects) || escapes(s.alternative, effects)) return true;
    for (const auto& c : s.cases)
      if (expression_escapes(c.value, effects) || escapes(c.body, effects)) return true;
  }
  return false;
}
void reject_references(const Expression& e, const std::map<std::string, bool>& effects) {
  const auto found = effects.find(e.text);
  if (e.kind == "function-ref" && found != effects.end() && found->second)
    throw std::runtime_error("throwing functions cannot become callback values: " + e.text);
  for (const auto& a : e.arguments) reject_references(a, effects);
}
void reject_references(const std::vector<Statement>& body, const std::map<std::string, bool>& effects) {
  for (const auto& s : body) {
    reject_references(s.value, effects); reject_references(s.index, effects);
    for (const auto& i : s.indices) reject_references(i, effects);
    for (const auto& p : s.path) reject_references(p.index, effects);
    reject_references(s.body, effects); reject_references(s.alternative, effects);
    for (const auto& c : s.cases) {
      reject_references(c.value, effects); reject_references(c.body, effects);
    }
  }
}
}
bool functions_use_source_errors(const std::vector<Function>& functions) {
  for (const auto& f : functions) if (f.throws_source_error || uses_errors(f.body)) return true;
  return false;
}
void infer_source_errors(std::vector<Function>& functions, const std::string& entry) {
  std::map<std::string, bool> effects;
  bool changed = true;
  while (changed) {
    changed = false;
    for (const auto& f : functions) {
      if (!effects[f.name] && escapes(f.body, effects)) { effects[f.name] = true; changed = true; }
    }
  }
  for (auto& f : functions) {
    f.throws_source_error = effects.at(f.name);
    if (f.no_source_throw && f.throws_source_error)
      throw std::runtime_error("@nothrow function can propagate a source error: " + f.name);
    if (!f.type_parameters.empty() && (f.throws_source_error || uses_errors(f.body)))
      throw std::runtime_error("source errors in generic functions are not connected");
    if (f.throws_source_error) {
      if (f.result_type != "void" || f.public_export || f.c_export || f.name == entry || !f.foreign_cpp.empty())
        throw std::runtime_error("escaping source errors require a private void function: " + f.name);
      for (const auto& p : f.parameters) {
        const bool guarded_box = f.koichiro_frees.count(p.name) && !owned_value_element(p.type).empty();
        if (!guarded_box && p.type != "bool" && (!integer_type(p.type) || integer_parameter_type(p.type)))
          throw std::runtime_error("throwing function parameters require copied scalars or @frees Box parameters");
      }
    }
    reject_references(f.body, effects);
  }
}
}

// @spatial
// @initcheck
