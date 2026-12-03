package kir

import "fmt"

func validateKenbiBackwardLoops(f Function) error {
	marked := false
	for _, s := range f.Body {
		for _, nested := range statementBodies(s) {
			if statementsMatchKenbi(nested, func(s Statement) bool { return s.KenbiGotoBackward }) {
				return fmt.Errorf("KIR function %s @goto_backward requires a top-level while loop", f.Name)
			}
		}
		if !s.KenbiGotoBackward {
			continue
		}
		if marked || s.Op != "while" || s.LoopBodyStart != 0 {
			return fmt.Errorf("KIR function %s @goto_backward requires one plain top-level while loop", f.Name)
		}
		exits := blockExits(s.Body)
		if exits&exitNext == 0 || exits&(exitBreak|exitContinue) != 0 {
			return fmt.Errorf("KIR function %s @goto_backward requires a reachable back edge and no jumps targeting the marked loop", f.Name)
		}
		marked = true
	}
	return nil
}

// KenbiBackwardLoopCount counts the validated per-function back edges.
func (m Module) KenbiBackwardLoopCount() int {
	count := 0
	for _, f := range m.Functions {
		for _, s := range f.Body {
			if s.KenbiGotoBackward {
				count++
			}
		}
	}
	return count
}

// Keep loop locals in a block so they are destroyed before the back edge.
// The pretest preserves zero-trip behavior. The backward edge is the only
// goto into the header, which is the shape modeled by Kenbi.
func cppKenbiBackwardLoop(padding, condition, body string) string {
	return fmt.Sprintf(`%[1]sif (!(%[2]s)) goto kir_backward_done;
%[1]skir_backward_head:
%[1]s{
%[3]s%[1]s}
%[1]sif (%[2]s) goto kir_backward_head; // @goto_backward
%[1]skir_backward_done:;
`, padding, condition, body)
}
