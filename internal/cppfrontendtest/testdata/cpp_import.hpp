#pragma once
#include <cstddef>
#include <array>
#include <cstdint>
#include <span>
#include <string_view>
#include <string>
namespace import_demo {
std::span<const std::string> words_span_result(std::span<const std::string>) noexcept;
std::span<const std::string,2> words_fixed_result(std::span<const std::string,2>) noexcept;
std::span<const std::uint64_t> empty_span_result() noexcept;
std::span<const std::uint64_t,0> empty_fixed_result() noexcept;
const std::string& text_ref(const std::string&) noexcept;
const std::array<std::string,2>& words_ref(const std::array<std::string,2>&) noexcept;
const std::int64_t& integer_ref(const std::int64_t&) noexcept;
std::string_view echo_view(std::string_view) noexcept;
std::string_view empty_view() noexcept;
std::uint64_t string_buffer(const char*, std::size_t, std::uint64_t, const char*, std::size_t) noexcept;
std::uint64_t buffer_mix(const std::uint64_t*,std::size_t,std::uint64_t,const std::uint8_t*,std::size_t) noexcept;
std::uint64_t byte_buffer(const std::uint8_t*,std::size_t) noexcept;
std::uint64_t word_span(std::span<const std::string>) noexcept;
std::uint64_t word_fixed_span(std::span<const std::string,2>) noexcept;
std::uint64_t empty_word_fixed_span(std::span<const std::string,0>) noexcept;
std::uint64_t word_row_span(std::span<const std::array<std::string,2>>) noexcept;
template<class T> std::uint64_t type_size() noexcept;
std::array<std::string,2> join_words(std::array<std::string,2>,const std::array<std::string,2>&) noexcept;
std::array<std::array<std::string,2>,2> swap_word_rows(const std::array<std::array<std::string,2>,2>&) noexcept;
std::array<std::string,0> empty_words(std::array<std::string,0>) noexcept;
std::uint64_t c_string_bytes(const char*) noexcept;
template<class T> T copy_value(const T&) noexcept;
std::uint64_t fixed_sum(std::span<const std::uint64_t,2>) noexcept;
std::uint64_t fixed_empty(std::span<const std::uint64_t,0>) noexcept;
std::uint64_t fixed_rows(std::span<const std::array<std::uint64_t,2>,2>) noexcept;
template<class T, std::uint64_t N, bool Reverse> std::array<T,N> sequence(T) noexcept;
template<auto V> decltype(V) literal() noexcept;
template<class R, class T> R convert(T) noexcept;
template<class T> T maximum(const T&, const T&) noexcept;
void reset() noexcept;
std::uint64_t calls() noexcept;
std::uint64_t text_bytes(std::string_view) noexcept;
std::string reverse_text(std::string_view) noexcept;
std::string append_text(std::string, const std::string&) noexcept;
std::uint64_t sum(std::span<const std::uint64_t>) noexcept;
std::uint64_t rows(std::span<const std::array<std::uint64_t,2>>) noexcept;
std::uint64_t add(const std::uint64_t&, std::uint64_t) noexcept;
std::array<std::uint64_t,2> change(const std::array<std::uint64_t,2>&, const std::uint64_t&) noexcept;
}
