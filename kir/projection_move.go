package kir

// A newly declared record cannot have escaped before its immediately adjacent
// field reads. Transfer disjoint owning fields only when those reads are the
// record's final mentions in this scope. Writes and nested reads also count;
// repeated fields retain copies. This analysis never rewrites KIR or bindings.
func cppProjectionMoves(statements []Statement) map[int]bool {
	lastMention := map[string]int{}
	var targets func([]Statement, int)
	targets = func(body []Statement, index int) {
		for _, s := range body {
			if s.Name != "" {
				lastMention[s.Name] = index
			}
			for _, nested := range statementBodies(s) {
				targets(nested, index)
			}
		}
	}
	for i, s := range statements {
		body := []Statement{s}
		targets(body, i)
		walkStatementExpressions(body, func(e Expression) {
			if e.Op == "variable" {
				lastMention[e.Name] = i
			}
		})
	}
	moves := map[int]bool{}
	for i, root := range statements {
		if root.Op != "declare" || !isRecord(root.Type) || !cppHeapStorageValue(root.Type) {
			continue
		}
		counts := map[string]int{}
		end := i + 1
		for end < len(statements) {
			s := statements[end]
			if !cppDirectRecordProjection(s, root) {
				break
			}
			counts[s.Value.Name]++
			end++
		}
		if lastMention[root.Name] >= end {
			continue
		}
		for j := i + 1; j < end; j++ {
			s := statements[j]
			if counts[s.Value.Name] == 1 && cppHeapStorageValue(s.Type) {
				moves[j] = true
			}
		}
	}
	return moves
}

func cppDirectRecordProjection(s, root Statement) bool {
	if s.Op != "declare" || s.Name == root.Name || s.Value == nil {
		return false
	}
	e := *s.Value
	if e.Op != "record-field" || e.Type != s.Type || len(e.Arguments) != 1 {
		return false
	}
	base := e.Arguments[0]
	_, fieldType, ok := RecordFieldInfo(root.Type, e.Name)
	return ok && fieldType == s.Type && base.Op == "variable" && base.Name == root.Name && base.Type == root.Type
}
