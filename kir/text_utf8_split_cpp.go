package kir

const cppTextUTF8SplitPrelude = `
template <typename R> static inline R kir_utf8_split(
    const std::string& text, const std::string& separator, std::int64_t limit) noexcept {
  std::size_t scalars = 0;
  if (!kir_utf8_valid(separator) ||
      !kir_utf8_scan(text, scalars, [](std::uint32_t, unsigned) noexcept {})) return R{};
  if (limit == 0) return R{true, {}};

  // Valid UTF-8 separators match only at scalar boundaries.
  if (!separator.empty()) return R{true, kir_text_split(text, separator, limit)};

  R result{};
  auto& fields = result.F1;
  const auto count = limit < 0 ? scalars : std::min<std::uint64_t>(scalars, limit);
  if (count > fields.max_size()) return result;
  fields.reserve(count);
  std::size_t offset = 0;
  kir_utf8_scan(text, scalars, [&](std::uint32_t, unsigned width) {
    if (fields.size() == count) return;
    // The final field owns the remainder when the caller capped the result.
    if (fields.size() + 1 == count) {
      fields.emplace_back(text, offset);
    } else {
      fields.emplace_back(text, offset, width);
      offset += width;
    }
  });
  result.F0 = true;
  return result;
}
`
