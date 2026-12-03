#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string dynamic_array_type(const std::string& element);
std::string dynamic_array_element(const std::string& type);
std::string dynamic_array_result_context(const std::string& result, const std::string& field_name);
std::string dynamic_array_segment_context(const Expression& segment, const std::string& element);
void check_dynamic_array(Expression& value, const std::string& expected);
bool lower_dynamic_array_spreads(Expression& value, const std::string& expected);
bool functions_use_dynamic_arrays(const std::vector<Function>& functions);
}
