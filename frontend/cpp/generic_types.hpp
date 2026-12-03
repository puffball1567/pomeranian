#pragma once
#include "checking.hpp"
namespace source_frontend {
std::string generic_parameter_name(const std::string& type);
std::string generic_parameter_type(const std::string& name, const std::string& constraint);
bool generic_type_arguments_available(const std::string& type,
    const checking::Signature& signature, const std::vector<std::string>& arguments);
std::string specialize_type(const std::string& type, const checking::Signature& signature,
    const std::vector<std::string>& arguments);
bool infer_type_parameters(const std::string& formal, const std::string& actual,
    std::map<std::string, std::string>& inferred);
bool satisfies_generic_constraint(const std::string& type, const std::string& constraint);
}
