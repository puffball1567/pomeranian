#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool tuple_type_ahead(const std::vector<Token>& tokens, std::size_t position);
std::string tuple_field_name(std::size_t index);
std::string tuple_index_field(const std::string& type, const Expression& index);
}
