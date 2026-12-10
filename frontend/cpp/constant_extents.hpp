#pragma once
#include "type_aliases.hpp"

namespace source_frontend {
std::vector<Token> extent_tokens(const std::vector<Token>& tokens, std::size_t& position,
                                const std::string& closing, const std::string& purpose = "array length");
std::vector<std::vector<Token>> fixed_array_suffixes(const std::vector<Token>& tokens, std::size_t& position);
std::string constant_extent(const std::vector<Token>& tokens, const AliasModule& module,
                            unsigned depth = 1, const std::string& namespace_scope = "");
std::string constant_alignment(const std::vector<std::vector<Token>>& clauses, const AliasModule& module,
                               const std::string& namespace_scope);
std::string alignment_descriptor(const std::vector<std::string>& slots);
Expression parse_extent_expression(const std::vector<Token>& tokens, const AliasModule& module,
                                   unsigned depth, const std::string& namespace_scope = "");
}
