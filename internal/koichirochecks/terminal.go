package koichirochecks

const TerminalLabelPrefix = "kir_terminal_"
const TerminalCall = "(kir_trap)();"
const TerminalPrimitive = "[[noreturn, maybe_unused]] static inline void kir_trap() noexcept { __builtin_trap(); }"

// A labeled terminal must keep its compiler-owned nonreturning implementation
// even when preprocessor definitions or native headers are present.
const TerminalMacroGuard = `#if defined(kir_trap) || defined(__builtin_trap)
#error "Pomeranian terminal paths require the compiler trap primitive"
#endif
`
