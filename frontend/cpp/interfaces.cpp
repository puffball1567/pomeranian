// @koichiro
#include "interfaces.hpp"
#include "type_aliases.hpp"
#include "records.hpp"
#include "terminators.hpp"
#include <set>
#include <stdexcept>

namespace source_frontend {
namespace {
class InterfaceParser {
  const std::vector<Token>& input;
  std::size_t position;
  std::vector<Token>& output;
  const std::string& peek() const { return input.at(position).text; }
  bool take(const std::string& text) {
    if (peek() != text) return false;
    ++position; return true;
  }
  [[noreturn]] void fail(const std::string& message) const {
    throw std::runtime_error(message + " in interface at byte " + std::to_string(input.at(position).offset));
  }
  void expect(const std::string& text) {
    if (!take(text)) fail("expected '" + text + "'");
  }
  void generated(const std::string& text) { output.push_back(Token{text, input.at(position).offset}); }
  void type(bool allow_void = false) {
    const auto first = position;
    if (!(allow_void && take("void"))) position = alias_type_end(input, position);
    output.insert(output.end(), input.begin() + first, input.begin() + position);
  }
  void method() {
    output.push_back(input.at(position++));
    std::set<std::string> parameters;
    if (!take(")")) {
      do {
        const auto name = peek();
        if (!source_alias_identifier(name) || name == "this") fail("invalid interface method parameter");
        if (!parameters.insert(name).second) fail("duplicate interface method parameter");
        if (parameters.size() > 64) fail("interface method parameter limit exceeded");
        output.push_back(input.at(position++)); expect(":"); generated(":"); type();
        if (!take(",")) break;
        generated(",");
      } while (peek() != ")");
      expect(")");
    }
    generated(")"); expect(":"); generated("=>"); type(true);
  }
public:
  InterfaceParser(const std::vector<Token>& tokens, std::size_t first, std::vector<Token>& expanded)
      : input(tokens), position(first), output(expanded) {}
  std::size_t parse() {
    const auto declaration = input.at(position++);
    if (!source_alias_identifier(peek())) fail("invalid interface name");
    output.push_back(Token{"type", declaration.offset, declaration.line_break_before});
    output.push_back(input.at(position++)); generated("=");
    if (peek() == "<") fail("generic interfaces are not supported yet");
    if (take("extends")) {
      unsigned bases = 0;
      do {
        if (++bases > 16) fail("interface extends exceeds 16 bases");
        if (!source_alias_identifier(peek())) fail("expected a named interface base");
        output.push_back(input.at(position++));
        unsigned members = 0;
        while (take(".")) {
          if (++members > 32) fail("interface base namespace path exceeds 32 members");
          generated(".");
          if (peek() != "default" && !source_alias_identifier(peek())) fail("invalid interface base namespace member");
          output.push_back(input.at(position++));
        }
        generated("&");
      } while (take(","));
    }
    expect("{"); generated("{");
    std::set<std::string> members;
    while (!take("}")) {
      if (peek().empty()) fail("unterminated interface declaration");
      if (take(";") || take(",")) continue;
      const auto name = peek();
      if (name == "readonly" && position + 1 < input.size() && input.at(position + 1).text != ":" && input.at(position + 1).text != "(")
        fail("readonly interface members are not supported yet");
      if (!record_field_name(name) || name == "this") fail("invalid interface member name");
      if (!members.insert(name).second) fail("duplicate interface member: " + name);
      if (members.size() > 64) fail("interface member limit exceeded");
      output.push_back(input.at(position++)); generated(":");
      if (peek() == "(") method();
      else { expect(":"); type(); }
      if (!take(";") && !take(",") && peek() != "}" && !implicit_terminator(input, position))
        fail("expected interface member separator");
      generated(";");
    }
    generated("}"); generated(";"); take(";");
    return position;
  }
};
}
std::vector<Token> expand_value_interfaces(const std::vector<Token>& tokens) {
  std::vector<Token> output;
  unsigned braces = 0, parentheses = 0, brackets = 0, declarations = 0;
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i);
    const bool top_level = braces == 0 && parentheses == 0 && brackets == 0;
    const bool boundary = i == 0 || token.line_break_before || tokens.at(i - 1).text == ";" || tokens.at(i - 1).text == "}";
    if (top_level && boundary && token.text == "interface") {
      if (++declarations > 64) throw std::runtime_error("interface declaration limit exceeded");
      i = InterfaceParser(tokens, i, output).parse() - 1;
      continue;
    }
    if (token.text == "{") ++braces;
    else if (token.text == "}" && braces != 0) --braces;
    if (token.text == "(") ++parentheses;
    else if (token.text == ")" && parentheses != 0) --parentheses;
    if (token.text == "[") ++brackets;
    else if (token.text == "]" && brackets != 0) --brackets;
    output.push_back(token);
  }
  return output;
}
}

// @spatial
// @initcheck
