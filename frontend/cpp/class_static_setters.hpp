#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
void append_class_static_setter(std::vector<Token>& output, const std::string& name,
    const std::string& member, const std::vector<Token>& parameters,
    const std::vector<Token>& body, std::size_t offset);
void check_class_static_accessor_pairs(const checking::Signatures& signatures);
// Reuse ordinary checked calls/branches; no static storage or receiver is created.
void lower_class_static_write(Statement& statement, const checking::Scope& scope,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument);
}
