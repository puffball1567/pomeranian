#pragma once
#include "syntax.hpp"
#include <functional>
namespace source_frontend {
std::string array_type(const std::string& length, const std::string& element);
std::string array_element(const std::string& type);
void check_array_literal(Expression& value, const std::string& expected);
void lower_array_spreads(Expression& value);
void check_array_concat(Expression& value, const std::string& flat_map_element);
void check_array_build(Expression& value);
void check_array_splice(Expression& value);
void check_array_flat(Expression& value);
std::string fixed_flat_map_chunk_context(const std::string& source, const std::string& result);
bool fixed_flat_map_owning_context(const std::string& source, const std::string& result);
bool direct_fixed_flat_map(const Expression& value, const std::string& expected);
std::string flat_map_return_context(const Expression& value, const std::string& element,
                                    bool owning_fallback, bool owning_destination);
std::string flat_map_owning_literal_context(const Expression& value, const std::string& element);
bool compatible_flat_map_chunks(const std::string& left, const std::string& right, const std::string& element);
bool flat_map_array_operand(const Expression& value);
using FlatMapItemChecker = std::function<void(Expression&, const std::string&, bool array_operand)>;
bool defer_flat_map_literal(Expression& value, const FlatMapItemChecker& check_item);
std::string resolve_inferred_flat_map_returns(std::vector<Statement>& body,
    const std::function<void(Expression&, const std::string&)>& check_literal);
bool join_flat_map_conditional(Expression& value, const std::string& element);
void lower_flat_map_returns(std::vector<Statement>& body, const std::string& result);
void check_array_copy(Expression& value);
bool array_algorithm_name(const std::string& name);
unsigned array_algorithm_arity(const std::string& kind);
bool array_find_kind(const std::string& kind);
void check_array_find_result(Expression& value, const std::string& element);
void check_array_algorithm(Expression& value);
void check_array_value_search(Expression& value);
void check_array_pattern(Expression& value);
void lower_array_rest(Expression& value);
void check_array_index(const std::string& type, const Expression& index);
void check_array_update(const Statement& statement);
}
