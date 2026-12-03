#pragma once
#include "type_aliases.hpp"

namespace source_frontend {
// Class qualifiers do not require a completed instance layout. This permits
// a class's constants to determine its own fixed-array field extents.
std::map<std::string, std::string> class_qualifiers_from_tokens(
    const std::vector<Token>& tokens, const std::set<std::string>& class_names);
void append_class_static_constant(std::vector<Token>& output,
    const std::string& name, const std::string& member,
    const std::vector<Token>& type, const std::vector<Token>& initializer,
    std::size_t offset);
}
