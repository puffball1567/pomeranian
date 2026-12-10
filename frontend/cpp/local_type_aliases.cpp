#include "local_type_aliases.hpp"
#include "generic_types.hpp"
#include "generic_copy_values.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include "classes.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool symbolic_alias_type(const std::string& type) {
  if (!generic_parameter_name(type).empty()) return true;
  const auto fixed = array_element(type);
  if (!fixed.empty()) return symbolic_alias_type(fixed);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return symbolic_alias_type(dynamic);
  const auto map = map_shape(type);
  if (!map.first.empty())
    return symbolic_alias_type(map.first) || symbolic_alias_type(map.second);
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type))
      if (symbolic_alias_type(field.second)) return true;
  }
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& parameter : shape.parameters)
      if (symbolic_alias_type(parameter)) return true;
    return symbolic_alias_type(shape.result);
  }
  return false;
}
}
void LocalTypeAliases::enter() { scopes.emplace_back(); }
void LocalTypeAliases::leave() { scopes.pop_back(); }
bool LocalTypeAliases::contains(const std::string& name) const {
  for (auto i = scopes.rbegin(); i != scopes.rend(); ++i)
    if (i->count(name)) return true;
  return false;
}
std::string LocalTypeAliases::resolve(const std::string& name) const {
  for (auto i = scopes.rbegin(); i != scopes.rend(); ++i) {
    const auto found = i->find(name);
    if (found == i->end()) continue;
    if (found->second.empty()) throw std::runtime_error("cyclic local type alias: " + name);
    return found->second;
  }
  return {};
}
void LocalTypeAliases::begin(const std::string& name, const AliasModule& module,
    const std::set<std::string>& parameters) {
  if (!source_alias_identifier(name) || name == "isize" || name == "usize" || name == "uintptr" ||
      name == "c_int" || name == "c_uint" || name == "c_long" || name == "c_ulong")
    throw std::runtime_error("reserved or invalid local type alias: " + name);
  if (parameters.count(name) || module.declared_types.count(name) || module.types.count(name) || module.namespaces.count(name) || module.runtime_names.count(name))
    throw std::runtime_error("local type alias conflicts with an enclosing type or namespace: " + name);
  if (scopes.back().count(name)) throw std::runtime_error("duplicate local type alias: " + name);
  if (scopes.back().size() == 256 || declarations == 1024)
    throw std::runtime_error("local type alias declaration limit exceeded");
  scopes.back().emplace(name, "");
  ++declarations;
  resolving = true;
}
void LocalTypeAliases::check_expansion(const std::string& type) const {
  if (resolving && type.size() > 65536)
    throw std::runtime_error("local type alias exceeds 65536 encoded bytes");
}
void LocalTypeAliases::finish(const std::string& name, const std::string& type) {
  check_expansion(type);
  // A direct T can retain ordinary generic borrow/consume semantics. Compound
  // value shapes need a universal copy proof for every symbolic leaf.
  if (symbolic_alias_type(type) && generic_parameter_name(type).empty() &&
      !generic_copy_value_type(type))
    throw std::runtime_error("compound local type aliases require provably copyable generic leaves");
  if (type.size() > 1048576 - bytes)
    throw std::runtime_error("local type aliases exceed 1048576 encoded bytes per source parser");
  scopes.back().at(name) = type;
  bytes += type.size();
  resolving = false;
}
bool LocalTypeAliases::mentions(const std::vector<Token>& tokens) const {
  for (const auto& token : tokens) if (contains(token.text)) return true;
  return false;
}
AliasModule LocalTypeAliases::overlay(const AliasModule& module) const {
  // Constant/type expressions need bindings, not a copy of the module's source
  // token stream. Runtime local values never enter this constant environment.
  AliasModule out;
  out.types = module.types;
  out.constants = module.constants;
  out.declared_types = module.declared_types;
  out.runtime_names = module.runtime_names;
  out.class_names = module.class_names;
  out.class_qualifiers = module.class_qualifiers;
  out.namespaces = module.namespaces;
  out.declaration_namespace = module.declaration_namespace;
  out.lexical_type_names = module.lexical_type_names;
  for (const auto& scope : scopes)
    for (const auto& [name, type] : scope) {
      out.lexical_type_names.insert(name);
      // A pending inner alias masks the outer type even while its extent is
      // parsed. Module values remain a separate constant-expression namespace.
      if (type.empty()) {
        out.types.erase(name);
        out.declared_types.erase(name);
        out.class_qualifiers.erase(name);
        continue;
      }
      out.types[name] = type;
      out.declared_types.insert(name);
      if (class_type_name(type))
        out.class_qualifiers[name] = type.substr(6, type.find(':', 6) - 6);
      else out.class_qualifiers.erase(name);
    }
  return out;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
