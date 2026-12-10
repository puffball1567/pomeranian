#pragma once
#include "channels.hpp"
#include "shared_boxes.hpp"
#include "tasks.hpp"
#include <string_view>

namespace source_frontend {
// These handle parameters already lower to a checked C++ borrow contract.
inline bool has_source_borrow_contract(const std::string& type) {
  return !channel_element(type).empty() || !task_element(type).empty() ||
      !shared_box_element(type).empty() || !weak_box_element(type).empty();
}

inline std::string_view source_koichiro_axis(std::string_view annotation) {
  if (annotation == "spatial") return "bounds";
  if (annotation == "initcheck") return "initialisation";
  if (annotation == "threadsafe") return "locks";
  if (annotation == "typecheck") return "taggedUnions";
  if (annotation == "refcheck") return "references";
  return {};
}
}
