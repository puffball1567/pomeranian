// @koichiro
#include "class_static_constants.hpp"
#include "class_static_methods.hpp"
#include "terminators.hpp"

namespace source_frontend {
std::map<std::string, std::string> class_qualifiers_from_tokens(
    const std::vector<Token>& tokens, const std::set<std::string>& class_names) {
  std::map<std::string, std::vector<std::string>> aliases;
  unsigned braces = 0;
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& text = tokens.at(i).text;
    const bool boundary = i == 0 || tokens.at(i).line_break_before ||
        tokens.at(i - 1).text == ";" || tokens.at(i - 1).text == "}";
    if (braces == 0 && boundary && text == "type" && i + 4 < tokens.size() &&
        tokens.at(i + 2).text == "=" && source_alias_identifier(tokens.at(i + 3).text) &&
        (tokens.at(i + 4).text == ";" || implicit_terminator(tokens, i + 4)))
      aliases[tokens.at(i + 3).text].push_back(tokens.at(i + 1).text);
    if (text == "{") ++braces;
    else if (text == "}" && braces != 0) --braces;
  }
  std::map<std::string, std::string> result;
  std::vector<std::string> work;
  for (const auto& name : class_names) { result.emplace(name, name); work.push_back(name); }
  for (std::size_t i = 0; i < work.size(); ++i) {
    // Copy before appending: vector growth must not invalidate the key.
    const auto name = work.at(i);
    const auto found = aliases.find(name);
    if (found == aliases.end()) continue;
    for (const auto& alias : found->second)
      if (result.emplace(alias, result.at(name)).second) work.push_back(alias);
  }
  return result;
}
void append_class_static_constant(std::vector<Token>& output,
    const std::string& name, const std::string& member,
    const std::vector<Token>& type, const std::vector<Token>& initializer,
    std::size_t offset) {
  const auto emit = [&](const std::string& text) { output.push_back(Token{text, offset}); };
  emit("const"); emit(class_static_target(name, member)); emit(":");
  output.insert(output.end(), type.begin(), type.end()); emit("=");
  output.insert(output.end(), initializer.begin(), initializer.end()); emit(";");
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
