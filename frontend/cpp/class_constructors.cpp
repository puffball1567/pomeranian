// @koichiro
#include "classes.hpp"
#include "records.hpp"
#include "local_arrows.hpp"
#include <map>
#include <set>
#include <stdexcept>

namespace source_frontend {
namespace {
class ConstructorLowering {
  Function& function;
  std::vector<Function>& helpers;
  std::map<std::string, std::string> fields;
  std::set<std::string> initialized;
  std::size_t group_ordinal = 0;
  std::string local(const std::string& field) const { return "$constructor_field_" + field; }
  void require(const std::string& field) const {
    if (!fields.count(field)) throw std::runtime_error("unknown constructor field: " + field);
    if (!initialized.count(field)) throw std::runtime_error("constructor field used before initialization: " + field);
  }
  Expression snapshot() const {
    Expression value{"class-new", "", {}, function.result_type};
    for (const auto& field : function.class_fields) {
      require(field.name); value.fields.push_back(field.name);
      value.arguments.push_back(Expression{"name", local(field.name), {}});
    }
    return value;
  }
  void expression(Expression& value) {
    if (value.kind == "record-field" && value.arguments.size() == 1 && value.arguments.front().kind == "name" && value.arguments.front().text == "this") {
      if (!fields.count(value.text)) { value.arguments.front() = snapshot(); return; }
      require(value.text); value = Expression{"name", local(value.text), {}}; return;
    }
    if (value.kind == "name" && value.text == "this") { value = snapshot(); return; }
    for (auto& argument : value.arguments) expression(argument);
  }
  bool needs_leaf(const Expression& value) const {
    if (value.kind == "record-field" && value.arguments.size() == 1 && value.arguments.front().kind == "name" && value.arguments.front().text == "this")
      return !initialized.count(value.text);
    if (value.kind == "name" && value.text == "this") return true;
    for (const auto& argument : value.arguments) if (needs_leaf(argument)) return true;
    return false;
  }
  void materialize_leaf(Expression& value, const ConstructorInitialization& group,
                        const std::string& result_type, std::size_t ordinal) {
    if (value.kind != "constructor-leaf" && value.kind != "constructor-switch-leaf" && value.kind != "constructor-try-leaf") {
      for (auto& argument : value.arguments) materialize_leaf(argument, group, result_type, ordinal);
      return;
    }
    Function leaf;
    // The module-wide helper slot distinguishes constructor overloads even
    // before their factory names are resolved to unique overload targets.
    leaf.name = "$constructor_leaf_" + function.name + "_" + std::to_string(helpers.size());
    leaf.result_type = result_type; leaf.constructor_snapshot = true;
    leaf.body = group.leaves.at(std::stoul(value.text));
    // Written incoming fields are compiler-owned mutable value parameters,
    // not immutable lexical captures or aliases into the caller's storage.
    for (const auto& field : group.fields) if (initialized.count(field))
      leaf.parameters.push_back(Parameter{local(field), fields.at(field)});
    // The creation site configures captures before checking the helper body.
    // Keep parents before nested helpers so each child sees its lexical scope.
    const auto helper_index = helpers.size();
    helpers.emplace_back();
    const auto before = initialized;
    const auto finish = [&]() {
      Statement result; result.kind = "return";
      if (group.fields.size() == 1) result.value = Expression{"name", local(group.fields.front()), {}};
      else {
        result.value = Expression{"record-new", "", {}};
        for (const auto& field : group.fields) {
          result.value.fields.push_back(field); result.value.arguments.push_back(Expression{"name", local(field), {}});
        }
      }
      return result;
    };
    if (value.kind == "constructor-switch-leaf") {
      auto& selected = leaf.body.front();
      expression(selected.value);
      for (auto& branch : selected.cases) {
        initialized = before; expression(branch.value);
        statements(branch.body, true); branch.body.push_back(finish());
      }
    } else if (value.kind == "constructor-try-leaf") {
      auto& selected = leaf.body.front();
      // Protected declarations do not become handler inputs. Incoming value
      // parameters survive unwinding and retain writes made before the error.
      for (auto* arm : {&selected.body, &selected.alternative}) {
        initialized = before;
        statements(*arm, true);
        if (falls_through(*arm)) arm->push_back(finish());
      }
    } else { statements(leaf.body, true); leaf.body.push_back(finish()); }
    initialized = before;
    value = Expression{"indirect-call", "", {local_arrow_reference(leaf)}};
    for (const auto& parameter : leaf.parameters)
      value.arguments.push_back(Expression{"name", parameter.name, {}});
    helpers.at(helper_index) = std::move(leaf);
  }
  void nested_statements(std::vector<Statement>& body, bool allow_completion) {
    // Only a non-fallthrough arm can own first-initialized locals without
    // exporting them into its parent's scope. Its return snapshots the whole
    // object, not an initialization group's private helper result.
    const bool completes = allow_completion && !falls_through(body);
    const auto before = initialized;
    statements(body, completes);
    initialized = before;
  }
  void statements(std::vector<Statement>& body, bool root) {
    if (root) split_constructor_continuations(body);
    std::vector<Statement> lowered;
    for (auto& statement : body) {
      ConstructorInitialization group;
      bool extracted = root && extract_constructor_initialization(statement, group);
      bool incoming = false;
      for (const auto& field : group.fields) incoming = incoming || initialized.count(field);
      if (root && (!extracted || needs_leaf(group.value) || incoming)) {
        ConstructorInitialization leaf_group;
        if (extract_constructor_leaf_initialization(statement, leaf_group, initialized)) {
          group = std::move(leaf_group); extracted = true;
        } else if (incoming) extracted = false;
      }
      if (extracted) {
        bool fresh = false;
        RecordFields shape;
        for (const auto& field : group.fields) {
          if (!fields.count(field)) throw std::runtime_error("unknown constructor field: " + field);
          fresh = fresh || !initialized.count(field);
          shape.emplace_back(field, fields.at(field));
        }
        if (fresh) {
          Statement declaration; declaration.kind = "let";
          const auto ordinal = group_ordinal++;
          declaration.name = group.fields.size() == 1 ? local(group.fields.front()) :
            "$constructor_group_" + std::to_string(ordinal);
          declaration.type = group.fields.size() == 1 ? fields.at(group.fields.front()) : record_type(shape);
          // Complex leaves execute as private immediate functions. Their local
          // scopes and field dependencies stay inside the selected call.
          materialize_leaf(group.value, group, declaration.type, ordinal);
          expression(group.value);
          declaration.value = std::move(group.value);
          const auto group_name = declaration.name;
          lowered.push_back(std::move(declaration));
          for (const auto& field : group.fields) {
            if (group.fields.size() > 1) {
              Statement field_value; field_value.kind = initialized.count(field) ? "assign" : "let";
              field_value.name = local(field); field_value.type = fields.at(field);
              field_value.value = Expression{"record-field", field, {Expression{"name", group_name, {}}}};
              lowered.push_back(std::move(field_value));
            }
            initialized.insert(field);
          }
          continue;
        }
      }
      if (statement.kind == "return") {
        if (!statement.value.kind.empty()) throw std::runtime_error("constructor cannot return a value");
        statement.value = snapshot(); lowered.push_back(std::move(statement)); continue;
      }
      if ((statement.kind == "let" || statement.kind == "const") && statement.name == "this")
        throw std::runtime_error("constructor cannot shadow this");
      if (statement.name == "this") {
        if ((statement.kind != "value-set" && statement.kind != "value-update") || statement.path.empty() || statement.path.front().field.empty())
          throw std::runtime_error("constructor writes require a named this field");
        const auto field = statement.path.front().field;
        if (!fields.count(field)) throw std::runtime_error("unknown constructor field: " + field);
        expression(statement.value);
        for (auto& step : statement.path) expression(step.index);
        const bool first = !initialized.count(field);
        if (first && (!root || statement.kind != "value-set" || statement.path.size() != 1))
          throw std::runtime_error("first field initialization requires an unconditional whole-field assignment: " + field);
        statement.name = local(field); statement.path.erase(statement.path.begin());
        if (statement.path.empty()) {
          if (first) {
            statement.kind = "let"; statement.type = fields.at(field); initialized.insert(field);
          } else if (statement.kind == "value-set") statement.kind = "assign";
          else {
            statement.kind = "assign";
            statement.value = Expression{"binary", statement.operation, {Expression{"name", local(field), {}}, statement.value}};
            statement.operation.clear();
          }
        }
      } else { expression(statement.value); expression(statement.index); }
      for (auto& index : statement.indices) expression(index);
      const bool allow_completion = root && (statement.kind == "if" || statement.kind == "block");
      nested_statements(statement.body, allow_completion);
      nested_statements(statement.alternative, allow_completion && statement.kind == "if");
      for (auto& branch : statement.cases) {
        expression(branch.value);
        nested_statements(branch.body, root && statement.kind == "switch");
      }
      lowered.push_back(std::move(statement));
    }
    body = std::move(lowered);
  }
public:
  ConstructorLowering(Function& input, std::vector<Function>& generated) : function(input), helpers(generated) {
    for (const auto& field : function.class_fields) fields.emplace(field.name, field.type);
  }
  void lower() {
    std::vector<Statement> defaults;
    for (const auto& field : function.class_fields) if (!field.default_value.kind.empty()) {
      Statement declaration; declaration.kind = "let"; declaration.name = local(field.name); declaration.type = field.type;
      declaration.value = field.default_value; expression(declaration.value);
      defaults.push_back(std::move(declaration)); initialized.insert(field.name);
    }
    statements(function.body, true);
    if (function.body.empty() || falls_through(function.body.back())) {
      Statement result; result.kind = "return"; result.value = snapshot(); function.body.push_back(std::move(result));
    }
    function.body.insert(function.body.begin(), defaults.begin(), defaults.end());
    function.class_fields.clear();
  }
};
}
void lower_class_constructor(Function& function, std::vector<Function>& helpers) { ConstructorLowering(function, helpers).lower(); }
}

// @spatial
// @initcheck
