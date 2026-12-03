package kir

const cppTextUTF8Prelude = `
#include <algorithm>
// Strict scalar-value decoding. No byte indexing or partial output is exposed.
template <typename Output> static inline bool kir_utf8_scan(const std::string& text, std::size_t& count, Output output) noexcept {
  count = 0;
  std::uint32_t point = 0, minimum = 0;
  unsigned remaining = 0, width = 0;
  for (unsigned char byte : text) {
    if (remaining == 0) {
      if (byte < 0x80) {
        if (count == static_cast<std::uint64_t>(std::numeric_limits<std::int64_t>::max())) return false;
        ++count; output(static_cast<std::uint32_t>(byte), 1u); continue;
      }
      if (byte >= 0xc2 && byte <= 0xdf) { point = byte & 0x1f; minimum = 0x80; remaining = 1; }
      else if (byte >= 0xe0 && byte <= 0xef) { point = byte & 0x0f; minimum = 0x800; remaining = 2; }
      else if (byte >= 0xf0 && byte <= 0xf4) { point = byte & 0x07; minimum = 0x10000; remaining = 3; }
      else return false;
      width = remaining + 1;
    } else {
      if ((byte & 0xc0) != 0x80) return false;
      point = (point << 6) | (byte & 0x3f); --remaining;
      if (remaining == 0) {
        if (point < minimum || point > 0x10ffff || (point >= 0xd800 && point <= 0xdfff)) return false;
        if (count == static_cast<std::uint64_t>(std::numeric_limits<std::int64_t>::max())) return false;
        ++count; output(point, width);
      }
    }
  }
  return remaining == 0;
}
[[maybe_unused]] static inline bool kir_utf8_valid(const std::string& text) noexcept {
  std::size_t count = 0;
  return kir_utf8_scan(text, count, [](std::uint32_t, unsigned) noexcept {});
}
template <typename R> static inline R kir_utf8_count(const std::string& text) noexcept {
  R result{}; std::size_t count = 0;
  if (!kir_utf8_scan(text, count, [](std::uint32_t, unsigned) noexcept {})) return result;
  result.F0 = true; result.F1 = static_cast<std::int64_t>(count); return result;
}
template <typename R> static inline R kir_utf8_decode(const std::string& text) noexcept {
  R result{}; std::size_t count = 0;
  if (!kir_utf8_scan(text, count, [](std::uint32_t, unsigned) noexcept {}) || count > result.F1.max_size()) return result;
  result.F1.reserve(count);
  kir_utf8_scan(text, count, [&](std::uint32_t point, unsigned) { result.F1.push_back(point); });
  result.F0 = true; return result;
}
template <typename R, typename Points> static inline R kir_utf8_encode(const Points& points) noexcept {
  R result{}; std::size_t size = 0;
  const auto limit = std::min<std::uint64_t>(result.F1.max_size(), static_cast<std::uint64_t>(std::numeric_limits<std::int64_t>::max()));
  for (std::uint32_t point : points) {
    if (point > 0x10ffff || (point >= 0xd800 && point <= 0xdfff)) return result;
    const std::size_t width = point < 0x80 ? 1 : point < 0x800 ? 2 : point < 0x10000 ? 3 : 4;
    if (width > limit || size > limit - width) return result;
    size += width;
  }
  result.F1.reserve(size);
  for (std::uint32_t point : points) {
    if (point < 0x80) result.F1.push_back(static_cast<char>(point));
    else if (point < 0x800) {
      result.F1.push_back(static_cast<char>(0xc0 | (point >> 6)));
      result.F1.push_back(static_cast<char>(0x80 | (point & 0x3f)));
    } else if (point < 0x10000) {
      result.F1.push_back(static_cast<char>(0xe0 | (point >> 12)));
      result.F1.push_back(static_cast<char>(0x80 | ((point >> 6) & 0x3f)));
      result.F1.push_back(static_cast<char>(0x80 | (point & 0x3f)));
    } else {
      result.F1.push_back(static_cast<char>(0xf0 | (point >> 18)));
      result.F1.push_back(static_cast<char>(0x80 | ((point >> 12) & 0x3f)));
      result.F1.push_back(static_cast<char>(0x80 | ((point >> 6) & 0x3f)));
      result.F1.push_back(static_cast<char>(0x80 | (point & 0x3f)));
    }
  }
  result.F0 = true; return result;
}
` + cppTextUTF8AccessPrelude + cppTextUTF8SearchPrelude + cppTextUTF8ReplacePrelude
