#pragma once
#include "syntax.hpp"

namespace source_frontend {
struct SourceDefaultExport {
  std::vector<Token> tokens;
  std::string local;
};
SourceDefaultExport extract_source_default_export(std::vector<Token> tokens);
}
