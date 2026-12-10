#pragma once
#include "records.hpp"
#include <functional>

namespace source_frontend {
bool native_union_type(const std::string& type);
std::string native_union_type(const RecordFields& fields, const std::vector<std::string>& alignments);
std::string native_union_field(const std::string& type, const std::string& field);
void lower_native_union_assignment(Statement& statement, Expression receiver,
    const std::function<void(Expression&, const std::string&)>& check);
}
