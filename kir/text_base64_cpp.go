package kir

const cppTextBase64Prelude = `
[[maybe_unused]] static inline int kir_text_base64_digit(unsigned char c, bool url) noexcept {
  if (c >= 'A' && c <= 'Z') return c - 'A';
  if (c >= 'a' && c <= 'z') return c - 'a' + 26;
  if (c >= '0' && c <= '9') return c - '0' + 52;
  if (c == (url ? '-' : '+')) return 62;
  if (c == (url ? '_' : '/')) return 63;
  return -1;
}
[[maybe_unused]] static inline bool kir_text_base64_write(std::string& value, std::size_t& position, char byte) noexcept {
  if (position >= value.size()) return false;
  value[position] = byte;
  ++position;
  return true;
}
template <bool Url> static inline char kir_text_base64_symbol(unsigned value) noexcept {
  if constexpr (Url) {
    constexpr char digits[] = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";
    return digits[value & 63];
  } else {
    constexpr char digits[] = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
    return digits[value & 63];
  }
}
template <typename R, bool Decode, bool Url>
static inline R kir_text_base64(const std::string& text) noexcept {
  R result{};
  if constexpr (Decode) {
    std::size_t count = text.size();
    if constexpr (Url) {
      if (count % 4 == 1) return result;
    } else {
      if (count % 4 != 0) return result;
      if (count != 0 && text[count - 1] == '=') --count;
      if (count != 0 && text[count - 1] == '=') --count;
    }
    // Validate alphabet, padding and unused tail bits before allocating output.
    for (std::size_t i = 0; i < count; ++i)
      if (kir_text_base64_digit(static_cast<unsigned char>(text[i]), Url) < 0) return result;
    const auto remainder = count % 4;
    if (remainder == 1) return result;
    if (remainder == 2 && (kir_text_base64_digit(static_cast<unsigned char>(text[count - 1]), Url) & 15) != 0) return result;
    if (remainder == 3 && (kir_text_base64_digit(static_cast<unsigned char>(text[count - 1]), Url) & 3) != 0) return result;
    result.F1.resize((count / 4) * 3 + (remainder == 0 ? 0 : remainder - 1));
    std::uint32_t accumulator = 0;
    unsigned bits = 0;
    std::size_t output = 0;
    for (std::size_t i = 0; i < count; ++i) {
      accumulator = (accumulator << 6) | static_cast<std::uint32_t>(kir_text_base64_digit(static_cast<unsigned char>(text[i]), Url));
      bits += 6;
      if (bits >= 8) {
        bits -= 8;
        if (!kir_text_base64_write(result.F1, output, static_cast<char>((accumulator >> bits) & 255))) return R{};
      }
    }
  } else {
    const auto groups = text.size() / 3;
    const auto remainder = text.size() % 3;
    const std::size_t extra = remainder == 0 ? 0 : Url ? remainder + 1 : 4;
    std::uint64_t capacity = result.F1.max_size();
    const auto contract = static_cast<std::uint64_t>(std::numeric_limits<std::int64_t>::max());
    if (capacity > contract) capacity = contract;
    if (extra > capacity || groups > (capacity - extra) / 4) return result;
    result.F1.resize(groups * 4 + extra);
    std::size_t input = 0, output = 0;
    while (text.size() - input >= 3) {
      const auto a = static_cast<unsigned char>(text[input++]);
      const auto b = static_cast<unsigned char>(text[input++]);
      const auto c = static_cast<unsigned char>(text[input++]);
      if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>(a >> 2))) return R{};
      if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>(((a & 3) << 4) | (b >> 4)))) return R{};
      if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>(((b & 15) << 2) | (c >> 6)))) return R{};
      if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>(c & 63))) return R{};
    }
    if (remainder != 0) {
      const auto a = static_cast<unsigned char>(text[input++]);
      const auto b = remainder == 2 ? static_cast<unsigned char>(text[input]) : 0;
      if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>(a >> 2))) return R{};
      if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>(((a & 3) << 4) | (b >> 4)))) return R{};
      if (remainder == 2) if (!kir_text_base64_write(result.F1, output, kir_text_base64_symbol<Url>((b & 15) << 2))) return R{};
      if constexpr (!Url) while (output < result.F1.size())
        if (!kir_text_base64_write(result.F1, output, '=')) return R{};
    }
  }
  result.F0 = true;
  return result;
}
`
