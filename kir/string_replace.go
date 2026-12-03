package kir

// Replacement scans only the original input, never newly inserted bytes.
const cppStringReplacePrelude = `
static inline void kir_string_replace_nonempty(std::string& result, const std::string& text,
    const std::string& needle, const std::string& replacement, bool all) noexcept {
  std::size_t cursor = 0;
  while (true) {
    const auto match = text.find(needle, cursor);
    if (match == std::string::npos) { result.append(text, cursor, std::string::npos); return; }
    result.append(text, cursor, match - cursor);
    result += replacement;
    cursor = match + needle.size();
    if (!all) { result.append(text, cursor, std::string::npos); return; }
  }
}
[[maybe_unused]] static inline std::string kir_string_replace(const std::string& text, const std::string& needle, const std::string& replacement, bool all) noexcept {
  std::string result;
  if (needle.empty()) {
    result += replacement;
    if (!all) { result += text; return result; }
    for (char byte : text) { result += byte; result += replacement; }
  } else {
    kir_string_replace_nonempty(result, text, needle, replacement, all);
  }
  return result;
}
`
