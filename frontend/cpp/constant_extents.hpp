#pragma once
#include "type_aliases.hpp"

namespace source_frontend {
std::vector<Token> extent_tokens(const std::vector<Token>& tokens, std::size_t& position,
                                const std::string& closing);
std::string constant_extent(const std::vector<Token>& tokens, const AliasModule& module,
                            unsigned depth = 1, const std::string& namespace_scope = "");
Expression parse_extent_expression(const std::vector<Token>& tokens, const AliasModule& module,
                                   unsigned depth, const std::string& namespace_scope = "");
}
