#pragma once
#include "source_modules.hpp"

namespace source_frontend {
struct SourceNamespaceView {
  std::map<std::string, std::string> values;
  std::map<std::string, Expression> constants;
  SourceTypeExports types;
};
// Immutable, compiler-only views. Identities never become runtime KIR values.
class SourceNamespaceViews {
  std::map<std::string, SourceNamespaceView> views;
public:
  bool contains(const std::string& identity) const;
  const SourceNamespaceView& at(const std::string& identity) const;
  std::string define(std::size_t module, const std::map<std::string, std::string>& values,
      const std::map<std::string, Expression>& constants, const SourceTypeExports& types);
  std::string types_only(const std::string& identity);
};
}
