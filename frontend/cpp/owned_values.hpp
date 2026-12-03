#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool managed_scalar_payload_type(const std::string& element);
std::string owned_value_type(const std::string& element);
std::string owned_value_element(const std::string& type);
bool owned_record_type(const std::string& type);
void check_owned_value(Expression& value, const std::string& expected);
bool functions_use_owned_values(const std::vector<Function>& functions);
}
