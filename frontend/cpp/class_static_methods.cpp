// @koichiro
#include "class_static_methods.hpp"
#include "classes.hpp"
#include "records.hpp"
#include "strings.hpp"
#include <stdexcept>

namespace source_frontend {
std::string class_static_target(const std::string& name, const std::string& member) {
  return "$class_static_" + name + "$" + member;
}
bool class_static_target_name(const std::string& name) {
  return name.rfind("$class_static_", 0) == 0;
}
Expression parse_class_static_reference(const std::vector<Token>& tokens,
                                        std::size_t& position, const std::string& name) {
  const auto qualifier = tokens.at(position).text;
  ++position;
  std::string member;
  if (tokens.at(position).text == ".") {
    ++position; member = tokens.at(position).text;
    if (!member_selector_name(member)) throw std::runtime_error("invalid static class member name");
    ++position;
  } else if (tokens.at(position).text == "[") {
    ++position;
    // Class selection is compile-time only: do not treat identifier keys as
    // expressions or allow runtime property dispatch.
    const auto& token = tokens.at(position).text;
    if (token.empty() || (token.front() != '\'' && token.front() != '"'))
      throw std::runtime_error("static class member requires a string-literal key");
    member = member_literal_key(Expression{"string-literal", string_literal_hex(token), {}});
    ++position;
    if (tokens.at(position).text != "]") throw std::runtime_error("expected ']' in static class member");
    ++position;
  } else throw std::runtime_error("class expression requires a qualified static member");
  Expression reference{"class-static-reference", class_static_target(name, member), {}};
  reference.fields = {qualifier};
  return reference;
}
void append_class_static_method(std::vector<Token>& output,
    const std::string& name, const std::string& member,
    const std::vector<Token>& parameters, const std::vector<Token>& result,
    const std::vector<Token>& body, std::size_t offset, bool getter,
    const std::vector<Token>& type_parameters) {
  const auto emit = [&](const std::string& text) { output.push_back(Token{text, offset}); };
  emit(getter ? "$class-static-getter" : "$class-static"); emit(member); emit("function"); emit(class_static_target(name, member));
  output.insert(output.end(), type_parameters.begin(), type_parameters.end());
  output.insert(output.end(), parameters.begin(), parameters.end()); emit(":");
  output.insert(output.end(), result.begin(), result.end());
  output.insert(output.end(), body.begin(), body.end());
}
}

// @spatial
// @initcheck
