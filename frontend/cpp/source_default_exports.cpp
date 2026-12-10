// @koichiro
#include "source_default_exports.hpp"
#include "type_aliases.hpp"
#include "terminators.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
std::string anonymous_name(const std::vector<Token>& tokens) {
  std::set<std::string> used;
  for (const auto& token : tokens) used.insert(token.text);
  for (std::size_t i = 0;; ++i) {
    const auto name = "_source_default_" + std::to_string(i);
    if (!used.count(name)) return name;
  }
}
}
SourceDefaultExport extract_source_default_export(std::vector<Token> tokens) {
  bool found = false;
  for (std::size_t i = 0; i + 1 < tokens.size(); ++i)
    if (tokens.at(i).text == "export" && tokens.at(i + 1).text == "default") { found = true; break; }
  if (!found) return {std::move(tokens), {}};
  SourceDefaultExport out;
  std::vector<std::string> closing;
  bool boundary = true;
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i);
    if (token.text == "export" && i + 1 < tokens.size() && tokens.at(i + 1).text == "default") {
      if (!closing.empty() || (!boundary && !token.line_break_before))
        throw std::runtime_error("default source exports must be top-level declarations");
      if (!out.local.empty()) throw std::runtime_error("duplicate default source export");
      const auto start = i + 2;
      if (start >= tokens.size()) throw std::runtime_error("incomplete default source export");
      const auto& value = tokens.at(start);
      if (value.text == "function") {
        auto function = value;
        function.line_break_before = function.line_break_before || token.line_break_before;
        // The lowered function replaces the annotated export token.
        for (auto comment = out.tokens.rbegin(); comment != out.tokens.rend() &&
             comment->koichiro_target == token.offset; ++comment)
          comment->koichiro_target = function.offset;
        out.tokens.push_back(std::move(function));
        if (start + 1 < tokens.size() && (tokens.at(start + 1).text == "(" || tokens.at(start + 1).text == "<")) {
          out.local = anonymous_name(tokens);
          out.tokens.push_back(Token{out.local, value.offset});
        } else if (start + 1 < tokens.size() && source_alias_identifier(tokens.at(start + 1).text))
          out.local = tokens.at(start + 1).text;
        else throw std::runtime_error("default function requires a name or parameter list");
        i = start; boundary = false; continue;
      }
      if (value.text == "(" || value.text == "<") {
        out.local = anonymous_name(tokens);
        out.tokens.push_back(Token{"const", token.offset, token.line_break_before});
        out.tokens.push_back(Token{out.local, value.offset});
        out.tokens.push_back(Token{"=", value.offset});
        i = start - 1; boundary = false; continue;
      }
      if (!source_alias_identifier(value.text)) throw std::runtime_error("default source export requires a function or declaration reference");
      out.local = value.text;
      auto end = start + 1;
      if (end < tokens.size() && tokens.at(end).text == ";") ++end;
      else if (!implicit_terminator(tokens, end)) throw std::runtime_error("default source export requires a declaration reference and terminator");
      i = end - 1; boundary = true; continue;
    }
    out.tokens.push_back(token);
    if (token.text == "(" || token.text == "[" || token.text == "{")
      closing.push_back(token.text == "(" ? ")" : token.text == "[" ? "]" : "}");
    else if (token.text == ")" || token.text == "]" || token.text == "}") {
      if (closing.empty() || closing.back() != token.text) throw std::runtime_error("unbalanced default source export delimiters");
      closing.pop_back();
    }
    boundary = closing.empty() && (token.text == ";" || token.text == "}");
  }
  if (!closing.empty()) throw std::runtime_error("unbalanced default source export delimiters");
  return out;
}
}

// @spatial
// @initcheck
