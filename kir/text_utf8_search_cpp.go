package kir

const cppTextUTF8SearchPrelude = `
template <typename R, bool Reverse> static inline R kir_utf8_search(
    const std::string& text, const std::string& needle) noexcept {
  if (!kir_utf8_valid(needle)) return R{};

  // In valid UTF-8 a nonempty valid needle starts on a scalar boundary.
  // The scanner validates the full text before publishing its scalar index.
  const auto match = Reverse ? text.rfind(needle) : text.find(needle);
  std::size_t count = 0;
  std::size_t offset = 0;
  std::int64_t index = match == 0 ? 0 : -1;
  const bool valid = kir_utf8_scan(text, count, [&](std::uint32_t, unsigned width) noexcept {
    offset += width;
    if (offset == match) index = static_cast<std::int64_t>(count);
  });
  if (!valid) return R{};
  return R{true, index};
}
`
