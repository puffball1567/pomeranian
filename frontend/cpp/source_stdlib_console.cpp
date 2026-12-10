#include "source_stdlib.hpp"
#include "dynamic_arrays.hpp"
#include "floating_point.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "syntax.hpp"
#include <stdexcept>

namespace source_frontend {
std::string standard_console_source() {
  return R"source(
export function print(text: string): boolean { return __pomecConsoleWrite(text, false, false); }
export function println(text: string): boolean { return __pomecConsoleWrite(text, true, false); }
export function log(text: string): boolean { return __pomecConsoleWrite(text, true, false); }
export function warn(text: string): boolean { return __pomecConsoleWrite(text, true, true); }
export function error(text: string): boolean { return __pomecConsoleWrite(text, true, true); }
export function flush(): boolean { return __pomecConsoleFlush(false); }
export function flushError(): boolean { return __pomecConsoleFlush(true); }
export function readByte(): {ok: boolean, eof: boolean, value: uint8} {
  return __pomecConsoleReadByte();
}
export function readLine(maxBytes: int64 = 4096): {ok: boolean, eof: boolean, tooLong: boolean, value: string} {
  return __pomecConsoleReadLine(maxBytes);
}
export function readBytes(maxBytes: int64): {ok: boolean, eof: boolean, value: Array<uint8>} {
  return __pomecConsoleReadBytes(maxBytes);
}
export function readAllBytes(maxBytes: int64 = 1048576): {ok: boolean, tooLong: boolean, value: Array<uint8>} {
  return __pomecConsoleReadAllBytes(maxBytes);
}
export function readAllText(maxBytes: int64 = 1048576): {ok: boolean, tooLong: boolean, value: string} {
  return __pomecConsoleReadAllText(maxBytes);
}
export function writeBytes(bytes: Array<uint8>): {ok: boolean, written: int64} {
  return __pomecConsoleWriteBytes(bytes, false);
}
export function writeErrorBytes(bytes: Array<uint8>): {ok: boolean, written: int64} {
  return __pomecConsoleWriteBytes(bytes, true);
}
)source";
}

bool lower_console_value_call(Expression& value) {
  const bool diagnostic = value.text == "$stdlib_console_warn" || value.text == "$stdlib_console_error";
  const bool newline = diagnostic || value.text == "$stdlib_console_log" || value.text == "$stdlib_console_println";
  if (!newline && value.text != "$stdlib_console_print") return false;
  if (!value.type_arguments.empty()) throw std::runtime_error("console output does not take type arguments");
  if (value.arguments.empty() || value.arguments.size() > 64)
    throw std::runtime_error("console output argument count mismatch: expected 1..64 values");
  for (const auto& argument : value.arguments)
    if (argument.kind == "argument-spread") throw std::runtime_error("console output requires individually supplied arguments");
  value.kind = "console-write-values";
  value.arguments.insert(value.arguments.begin(), {
      Expression{"boolean", newline ? "true" : "false", {}},
      Expression{"boolean", diagnostic ? "true" : "false", {}}});
  return true;
}

void check_console_operation(Expression& value) {
  if (value.kind == "console-write-values") {
    for (std::size_t i = 2; i < value.arguments.size(); ++i) {
      const auto& type = value.arguments.at(i).type;
      if (!numeric_type(type) && !numeric_parameter_type(type) && type != "bool" && type != "string")
        throw std::runtime_error("console output accepts strings, booleans and numeric scalars");
    }
    value.type = "bool";
    value.text.clear();
    return;
  }
  if (value.kind == "console-read-all-bytes" || value.kind == "console-read-all-text") {
    if (value.arguments.size() != 1 || !value.type_arguments.empty() || value.arguments.front().type != "i64")
      throw std::runtime_error("whole-stream console input requires one int64 limit");
    const auto payload = value.kind == "console-read-all-bytes" ? dynamic_array_type("u8") : "string";
    value.type = record_type({{"ok", "bool"}, {"tooLong", "bool"}, {"value", payload}});
    value.text.clear();
    return;
  }
  if (value.kind == "console-read-bytes") {
    if (value.arguments.size() != 1 || !value.type_arguments.empty() || value.arguments.front().type != "i64")
      throw std::runtime_error("readBytes requires one int64 limit");
    value.type = record_type({{"eof", "bool"}, {"ok", "bool"}, {"value", dynamic_array_type("u8")}});
    value.text.clear();
    return;
  }
  if (value.kind == "console-write-bytes") {
    if (value.arguments.size() != 2 || !value.type_arguments.empty() ||
        dynamic_array_element(value.arguments.front().type) != "u8" || value.arguments.at(1).type != "bool")
      throw std::runtime_error("binary console output requires Array<uint8> and a boolean stream selector");
    value.type = record_type({{"ok", "bool"}, {"written", "i64"}});
    value.text.clear();
    return;
  }
  if (value.kind == "console-read-byte" || value.kind == "console-read-line") {
    const bool line = value.kind == "console-read-line";
    if (!value.type_arguments.empty() ||
        (!line && !value.arguments.empty()) ||
        (line && (value.arguments.size() != 1 || value.arguments.front().type != "i64")))
      throw std::runtime_error("console input requires zero arguments for readByte or one int64 limit for readLine");
    value.type = line ? record_type({{"eof", "bool"}, {"ok", "bool"}, {"tooLong", "bool"}, {"value", "string"}})
                      : record_type({{"eof", "bool"}, {"ok", "bool"}, {"value", "u8"}});
    value.text.clear();
    return;
  }
  if (value.kind == "console-flush") {
    if (value.arguments.size() != 1 || !value.type_arguments.empty() ||
        value.arguments.front().type != "bool")
      throw std::runtime_error("console flush requires a boolean stream selector");
  } else if (value.arguments.size() != 3 || !value.type_arguments.empty() ||
             value.arguments.at(0).type != "string" ||
             value.arguments.at(1).type != "bool" || value.arguments.at(2).type != "bool") {
    throw std::runtime_error("console write requires string text and two boolean flags");
  }
  value.type = "bool";
  value.text.clear();
}
}

// @koichiro
// @spatial
// @initcheck
