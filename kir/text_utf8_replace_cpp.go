package kir

const cppTextUTF8ReplacePrelude = `
// Check replacement sizing before reserving or publishing output.
[[maybe_unused]] static inline bool kir_utf8_replacement_size(
    std::uint64_t bytes, std::uint64_t needle, std::uint64_t replacement,
    std::uint64_t matches, std::uint64_t capacity, std::uint64_t& total) noexcept {
  total = 0;
  if (needle != 0 && matches > bytes / needle) return false;
  const auto retained = bytes - matches * needle;
  if (retained > capacity || (matches != 0 && replacement > (capacity - retained) / matches)) return false;
  total = retained + matches * replacement;
  return true;
}
template <typename R, bool All> static inline R kir_utf8_replace(
    const std::string& text, const std::string& needle, const std::string& replacement) noexcept {
  std::size_t scalars = 0;
  if (!kir_utf8_valid(needle) || !kir_utf8_valid(replacement) ||
      !kir_utf8_scan(text, scalars, [](std::uint32_t, unsigned) noexcept {})) return R{};

  std::uint64_t matches = 0;
  if (needle.empty()) {
    matches = All ? static_cast<std::uint64_t>(scalars) + 1 : 1;
  } else {
    std::size_t cursor = 0;
    while (true) {
      const auto found = text.find(needle, cursor);
      if (found == std::string::npos) break;
      ++matches;
      if (!All) break;
      cursor = found + needle.size();
    }
  }

  R result{};
  auto& output = result.F1;
  const auto capacity = std::min<std::uint64_t>(output.max_size(), std::numeric_limits<std::int64_t>::max());
  std::uint64_t size = 0;
  if (!kir_utf8_replacement_size(text.size(), needle.size(), replacement.size(), matches, capacity, size)) return result;
  output.reserve(static_cast<std::size_t>(size));
  if (!needle.empty()) {
    kir_string_replace_nonempty(output, text, needle, replacement, All);
  } else {
    output += replacement;
    if constexpr (All) {
      std::size_t offset = 0;
      kir_utf8_scan(text, scalars, [&](std::uint32_t, unsigned width) {
        output.append(text, offset, width);
        output += replacement;
        offset += width;
      });
    } else {
      output += text;
    }
  }
  result.F0 = true;
  return result;
}
`
