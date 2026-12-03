#pragma once
#include <cstddef>
#include "checking.hpp"
namespace source_frontend {
std::string generic_argument_context(const checking::Signature& signature,
    const std::vector<Expression>& arguments, std::size_t index,
    const std::vector<std::string>& supplied = {});
std::map<std::string, std::string> generic_argument_evidence(
    const checking::Signature& signature, const std::vector<Expression>& arguments,
    std::size_t count, const std::vector<std::string>& supplied);
}
