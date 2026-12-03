#pragma once
#include "class_factories.hpp"

namespace source_frontend {
struct ClassParameterProperty {
  ClassFieldTokens field;
  bool readonly = false;
};
// Remove source-only property modifiers and initialize each property from its
// checked value parameter before the user constructor body.
std::vector<ClassParameterProperty> expand_class_parameter_properties(
    ClassConstructorTokens& constructor);
}
