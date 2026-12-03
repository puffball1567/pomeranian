#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string class_static_target(const std::string& name, const std::string& member);
bool class_static_target_name(const std::string& name);
// Resolve a nominal class/alias qualifier without creating a runtime receiver.
Expression parse_class_static_reference(const std::vector<Token>& tokens,
                                        std::size_t& position, const std::string& class_name);
void append_class_static_method(std::vector<Token>& output,
    const std::string& name, const std::string& member,
    const std::vector<Token>& parameters, const std::vector<Token>& result,
    const std::vector<Token>& body, std::size_t offset, bool getter = false,
    const std::vector<Token>& type_parameters = {});
}
