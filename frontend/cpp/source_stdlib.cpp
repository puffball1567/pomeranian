// @koichiro
#include "source_stdlib.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
using Factory = std::string (*)();
Factory module_factory(std::string_view name) {
  if (name == "std/numeric") return standard_numeric_source;
  if (name == "std/text") return standard_text_source;
  if (name == "std/console") return standard_console_source;
  return nullptr;
}
}
bool standard_module_supported(std::string_view name) { return module_factory(name) != nullptr; }
std::string standard_module_source(std::string_view name) {
  const auto factory = module_factory(name);
  if (factory == nullptr) throw std::runtime_error("unsupported standard source module");
  return factory();
}
}

// @spatial
// @initcheck
