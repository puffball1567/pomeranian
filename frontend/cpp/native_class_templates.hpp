#pragma once
#include "syntax.hpp"

namespace source_frontend {
struct NativeClassTemplateArgument { std::string kind, type, value; };
std::string native_class_template_literal(const std::vector<Token>& tokens, std::size_t& position);
std::string native_class_template_type(const std::string& header, const std::string& symbol,
    const std::vector<NativeClassTemplateArgument>& arguments);
}
