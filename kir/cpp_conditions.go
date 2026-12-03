package kir

// Binary equality normally has a full outer pair; a floating equality can
// instead be a helper call. An if/while supplies its own pair, so remove one
// existing pair without damaging helper names or changing operand evaluation.
func cppControlCondition(e Expression, code string) string {
	if e.Op == "binary" && e.Operator == "==" && len(code) > 1 && code[0] == '(' && code[len(code)-1] == ')' {
		return code[1 : len(code)-1]
	}
	return code
}
