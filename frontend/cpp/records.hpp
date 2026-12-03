#pragma once
#include "syntax.hpp"
#include <utility>

namespace source_frontend {
using RecordFields = std::vector<std::pair<std::string, std::string>>;
bool record_type_name(const std::string& type);
bool positional_tuple_type(const std::string& type);
std::string positional_tuple_field(const std::string& type, std::size_t index);
bool record_field_name(const std::string& name);
bool member_selector_name(const std::string& name);
std::string member_literal_key(const Expression& expression);
std::string record_literal_key(const Expression& expression);
std::string record_source_field(const std::string& token);
std::string record_type(RecordFields fields);
RecordFields record_fields(const std::string& type);
std::string record_field_type(const std::string& type, const std::string& name);
unsigned value_storage_units(const std::string& type);
bool comparable_value_type(const std::string& type);
void check_record_literal(Expression& expression, const std::string& expected);
void lower_record_spreads(Expression& expression);
void check_record_merge(Expression& expression, const std::string& expected);
void lower_record_rest(Expression& expression);
}
