package kir

const cppTextUTF8AccessPrelude = `
template <typename R> static inline R kir_utf8_at(const std::string& text, std::int64_t index) noexcept {
  if (index < 0) return R{};
  const auto target = static_cast<std::uint64_t>(index);
  std::size_t count = 0;
  std::uint32_t selected = 0;
  const bool valid = kir_utf8_scan(text, count, [&](std::uint32_t point, unsigned) noexcept {
    if (count - 1 == target) selected = point;
  });
  if (!valid || target >= count) return R{};
  return R{true, selected};
}
template <typename R> static inline R kir_utf8_slice(const std::string& text,
    std::int64_t start, std::int64_t end) noexcept {
  if (start < 0 || end < start) return R{};
  const auto first = static_cast<std::uint64_t>(start);
  const auto last = static_cast<std::uint64_t>(end);
  std::size_t count = 0;
  std::size_t offset = 0, first_byte = 0, last_byte = 0;
  const bool valid = kir_utf8_scan(text, count, [&](std::uint32_t, unsigned width) noexcept {
    offset += width;
    if (count == first) first_byte = offset;
    if (count == last) last_byte = offset;
  });
  if (!valid || last > count) return R{};
  return R{true, text.substr(first_byte, last_byte - first_byte)};
}
`
