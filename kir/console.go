package kir

import "fmt"

func consoleOperation(op string) bool {
	switch op {
	case "console-write", "console-write-values", "console-flush", "console-read-byte", "console-read-line", "console-read-bytes", "console-read-all-bytes", "console-read-all-text", "console-write-bytes":
		return true
	}
	return false
}

func consoleUsage(module Module) map[string]bool {
	used := map[string]bool{}
	for _, f := range module.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if consoleOperation(e.Op) {
				used[e.Op] = true
			}
		})
	}
	return used
}

func validateConsoleOperation(e Expression) error {
	return validateFunctionConsoleOperation(Function{}, e)
}

func validateFunctionConsoleOperation(fn Function, e Expression) error {
	if e.Name != "" || e.Target != "" || e.Value != "" ||
		e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("console operation carries unrelated metadata")
	}
	if e.Op == "console-read-byte" || e.Op == "console-read-line" {
		return validateConsoleInput(e)
	}
	if e.Op == "console-read-bytes" || e.Op == "console-write-bytes" {
		return validateConsoleBytes(e)
	}
	if e.Op == "console-read-all-bytes" || e.Op == "console-read-all-text" {
		return validateConsoleReadAll(e)
	}
	if e.Type != TypeBool {
		return fmt.Errorf("console output requires a boolean result")
	}
	if e.Op == "console-write-values" {
		return validateConsoleValues(fn, e.Arguments)
	}
	if e.Op == "console-flush" {
		if len(e.Arguments) != 1 || e.Arguments[0].Type != TypeBool {
			return fmt.Errorf("console flush requires a boolean stream selector")
		}
		return nil
	}
	if len(e.Arguments) != 3 || e.Arguments[0].Type != TypeString ||
		e.Arguments[1].Type != TypeBool || e.Arguments[2].Type != TypeBool {
		return fmt.Errorf("console write requires string text, boolean newline and stderr flags, and a boolean result")
	}
	return nil
}

const cppConsolePrelude = `
static inline bool kir_console_write(const std::string& text, bool newline, bool diagnostic) noexcept {
  auto* const stream = diagnostic ? stderr : stdout;
  if (!text.empty() && std::fwrite(text.data(), 1, text.size(), stream) != text.size()) return false;
  return !newline || std::fputc('\n', stream) != EOF;
}
`
