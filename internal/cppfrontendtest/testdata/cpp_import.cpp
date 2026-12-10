// @koichiro
#include "cpp_import.hpp"
#include <cstdlib>
namespace import_demo {
static std::uint64_t count = 0;
std::span<const std::string> words_span_result(std::span<const std::string> value) noexcept { ++count; return value; }
std::span<const std::string,2> words_fixed_result(std::span<const std::string,2> value) noexcept { ++count; return value; }
std::span<const std::uint64_t> empty_span_result() noexcept { ++count; return {}; }
std::span<const std::uint64_t,0> empty_fixed_result() noexcept { ++count; return {}; }
const std::string& text_ref(const std::string& value) noexcept { ++count; return value; }
const std::array<std::string,2>& words_ref(const std::array<std::string,2>& value) noexcept { ++count; return value; }
const std::int64_t& integer_ref(const std::int64_t& value) noexcept { ++count; return value; }
std::string_view echo_view(std::string_view value) noexcept {
  ++count; return value;
}
std::string_view empty_view() noexcept {
  ++count; return {};
}
// @borrows(a)
// @borrows(b)
std::uint64_t string_buffer(const char* a, std::size_t an, std::uint64_t bias, const char* b, std::size_t bn) noexcept {
  ++count;
  if ((an == 0 && a != nullptr) || (bn == 0 && b != nullptr)) std::_Exit(87);
  auto result = bias;
  for (std::size_t i=0; i<an; ++i) result += static_cast<unsigned char>(a[i]);
  for (std::size_t i=0; i<bn; ++i) result += static_cast<unsigned char>(b[i]);
  return result;
}
// @borrows(a)
// @borrows(b)
std::uint64_t buffer_mix(const std::uint64_t* a,std::size_t an,std::uint64_t bias,const std::uint8_t* b,std::size_t bn) noexcept {
  ++count; if(an==0 && a!=nullptr) std::_Exit(87);
  auto result=bias; for(std::size_t i=0;i<an;++i) result+=a[i]; for(std::size_t i=0;i<bn;++i) result+=b[i]; return result;
}
// @borrows(data)
std::uint64_t byte_buffer(const std::uint8_t* data,std::size_t size) noexcept {
  ++count; if(size==0 && data!=nullptr) std::_Exit(87);
  std::uint64_t result=0; for(std::size_t i=0;i<size;++i) result+=data[i]; return result;
}
std::uint64_t word_span(std::span<const std::string> words) noexcept {
  ++count; std::uint64_t result=0; for(const auto& word:words) for(char c:word) result+=static_cast<unsigned char>(c); return result;
}
std::uint64_t word_fixed_span(std::span<const std::string,2> words) noexcept {
  ++count; std::uint64_t result=0; for(const auto& word:words) for(char c:word) result+=static_cast<unsigned char>(c); return result;
}
std::uint64_t empty_word_fixed_span(std::span<const std::string,0> words) noexcept {
  ++count; return words.size();
}
std::uint64_t word_row_span(std::span<const std::array<std::string,2>> rows) noexcept {
  ++count; std::uint64_t result=0; for(const auto& row:rows) for(const auto& word:row) for(char c:word) result+=static_cast<unsigned char>(c); return result;
}
std::array<std::string,2> join_words(std::array<std::string,2> words,const std::array<std::string,2>& suffix) noexcept {
  ++count; words[0]+=suffix[1]; words[1]+=suffix[0]; return words;
}
std::array<std::array<std::string,2>,2> swap_word_rows(const std::array<std::array<std::string,2>,2>& rows) noexcept {
  ++count; return {rows[1],rows[0]};
}
std::array<std::string,0> empty_words(std::array<std::string,0> words) noexcept {
  ++count; return words;
}
// @borrows(text)
std::uint64_t c_string_bytes(const char* text) noexcept {
  ++count; std::uint64_t result=0;
  for (const char* p=text; *p!='\0'; ++p) result+=static_cast<unsigned char>(*p);
  return result;
}
template<class T> T copy_value(const T& value) noexcept { ++count; return value; }
template<class T> std::uint64_t type_size() noexcept { ++count; return sizeof(T); }
template std::uint64_t type_size<std::string>() noexcept;
template std::string copy_value(const std::string&) noexcept;
template std::array<std::array<std::string,2>,2> copy_value(const std::array<std::array<std::string,2>,2>&) noexcept;
template std::array<std::string,0> copy_value(const std::array<std::string,0>&) noexcept;
template std::array<std::array<std::uint64_t,2>,2> copy_value(const std::array<std::array<std::uint64_t,2>,2>&) noexcept;
template std::array<std::uint64_t,0> copy_value(const std::array<std::uint64_t,0>&) noexcept;
std::uint64_t fixed_sum(std::span<const std::uint64_t,2> values) noexcept {
  ++count; std::uint64_t result=0; for(auto value:values) result+=value; return result;
}
std::uint64_t fixed_empty(std::span<const std::uint64_t,0> values) noexcept {
  ++count; return values.size();
}
std::uint64_t fixed_rows(std::span<const std::array<std::uint64_t,2>,2> values) noexcept {
  ++count; std::uint64_t result=0; for(const auto& row:values) for(auto value:row) result+=value; return result;
}
template<class T, std::uint64_t N, bool Reverse> std::array<T,N> sequence(T seed) noexcept {
  ++count; std::array<T,N> result{};
  for (std::uint64_t i=0; i<N; ++i) result[Reverse ? N-1-i : i] = seed + static_cast<T>(i);
  return result;
}
template<auto V> decltype(V) literal() noexcept { ++count; return V; }
template std::array<std::uint64_t,2> sequence<std::uint64_t,2,false>(std::uint64_t) noexcept;
template std::array<std::uint64_t,2> sequence<std::uint64_t,2,true>(std::uint64_t) noexcept;
template std::array<std::uint64_t,0> sequence<std::uint64_t,0,false>(std::uint64_t) noexcept;
template std::int64_t literal<static_cast<std::int64_t>(-9223372036854775807LL-1LL)>() noexcept;
template std::uint64_t literal<static_cast<std::uint64_t>(18446744073709551615ULL)>() noexcept;
template<class R, class T> R convert(T value) noexcept {
  ++count; return static_cast<R>(value);
}
template<class T> T maximum(const T& a, const T& b) noexcept {
  ++count; return a > b ? a : b;
}
template std::uint32_t convert<std::uint32_t, std::uint64_t>(std::uint64_t) noexcept;
template std::uint64_t convert<std::uint64_t, std::uint32_t>(std::uint32_t) noexcept;
template std::int64_t maximum<std::int64_t>(const std::int64_t&, const std::int64_t&) noexcept;
void reset() noexcept { count = 0; }
std::uint64_t calls() noexcept { return count; }
std::string append_text(std::string text, const std::string& suffix) noexcept {
  ++count;
  text.append(suffix);
  return text;
}
std::string reverse_text(std::string_view text) noexcept {
  ++count;
  return std::string(text.rbegin(), text.rend());
}
std::uint64_t text_bytes(std::string_view text) noexcept {
  ++count; std::uint64_t result = 0;
  for (char byte : text) result += static_cast<unsigned char>(byte);
  return result;
}
std::uint64_t sum(std::span<const std::uint64_t> values) noexcept {
  ++count; std::uint64_t result = 0;
  for (auto value : values) result += value;
  return result;
}
std::uint64_t rows(std::span<const std::array<std::uint64_t,2>> values) noexcept {
  ++count; std::uint64_t result = 0;
  for (const auto& row : values) for (auto value : row) result += value;
  return result;
}
std::uint64_t add(const std::uint64_t& a, std::uint64_t b) noexcept { ++count; return a + b; }
std::array<std::uint64_t,2> change(const std::array<std::uint64_t,2>& input, const std::uint64_t& bias) noexcept {
  ++count; auto result = input; result[0] += bias; return result;
}
}
