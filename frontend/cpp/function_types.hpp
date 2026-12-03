#pragma once
#include <string>
#include <vector>
namespace source_frontend {
struct FunctionShape { std::vector<std::string> parameters; std::string result; };
std::string json_string(const std::string& value);
std::string function_type(const std::vector<std::string>& parameters, const std::string& result);
bool is_function_type(const std::string& type);
FunctionShape function_shape(const std::string& type);
}
