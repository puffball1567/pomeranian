package kir

import (
	"fmt"
	"go-to-nim/internal/kenbichecks"
)

func validKenbiTerminal(s Statement) bool {
	if s.KenbiAdopts || s.KenbiGotoFinally || s.KenbiGotoBackward ||
		s.KenbiCopy || s.KenbiMem || s.KenbiAllocator || s.KenbiMove || len(s.KenbiCalls) != 0 {
		return false
	}
	return s.Op == "trap" || s.Op == "discard" && s.Value != nil && s.Value.Op == "runtime-assert"
}

// KenbiTerminalCount counts compiler-owned labeled fail-stop paths.
func (m Module) KenbiTerminalCount() int {
	var visit func([]Statement) int
	visit = func(body []Statement) int {
		count := 0
		for _, s := range body {
			if s.KenbiGotoNoreturn {
				count++
			}
			for _, nested := range statementBodies(s) {
				count += visit(nested)
			}
		}
		return count
	}
	count := 0
	for _, f := range m.Functions {
		count += visit(f.Body)
	}
	return count
}

// A jump within the terminal's own lexical scope preserves trap semantics.
// A jump to a shared function-tail label could run destructors on the way.
func emitCPPKenbiTerminal(symbol string, localIndex *int, padding string) string {
	label := fmt.Sprintf("%s%x_%d", kenbichecks.TerminalLabelPrefix, symbol, *localIndex)
	*localIndex++
	return fmt.Sprintf("%[1]sgoto %[2]s;\n%[1]s// @goto_noreturn\n%[1]s%[2]s:\n%[1]s%[3]s\n",
		padding, label, kenbichecks.TerminalCall)
}
