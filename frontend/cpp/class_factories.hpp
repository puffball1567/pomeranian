#pragma once
#include "syntax.hpp"

namespace source_frontend {
inline constexpr std::size_t ClassExpansionTokenLimit = 262144;
struct ClassFieldTokens {
  std::string name;
  std::vector<Token> type, initializer;
};
struct ClassConstructorTokens {
  std::vector<Token> parameters, body;
};
// Emit one explicit overload, or the implicit field-order constructor.
void append_class_factory(std::vector<Token>& output, const std::string& name,
                          const std::vector<ClassFieldTokens>& fields,
                          const ClassConstructorTokens* constructor,
                          std::size_t offset);
}
