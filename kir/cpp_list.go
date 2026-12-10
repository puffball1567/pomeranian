package kir

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// CPPListContract pairs a native intrusive-list declaration with its drain.
type CPPListContract struct {
	NodeType string `json:"nodeType"`
	Link     string `json:"link"`
	Head     string `json:"head"`
}

func hasCPPList(functions []Function) bool {
	return slices.ContainsFunc(functions, func(f Function) bool { return f.CPPList != nil })
}

func validateCPPListBindings(functions []Function) error {
	byType := make(map[string]Function)
	for _, f := range functions {
		list := f.CPPList
		if list == nil {
			continue
		}
		if previous, ok := byType[list.NodeType]; ok &&
			(previous.ForeignCPP.Header != f.ForeignCPP.Header || previous.ForeignCPP.Symbol != f.ForeignCPP.Symbol ||
				*previous.CPPList != *list) {
			return fmt.Errorf("@list type %s must identify one native adapter and drain in this translation unit", list.NodeType)
		}
		byType[list.NodeType] = f
	}
	return nil
}

var (
	cppListDirective = regexp.MustCompile(`^@(?:list|drains)\b`)
	cppListFor       = regexp.MustCompile(`\bfor\s*\(\s*([A-Za-z_][A-Za-z_0-9]*)\s*=\s*([A-Za-z_][A-Za-z_0-9]*)\s*;\s*([A-Za-z_][A-Za-z_0-9]*)\s*!=\s*nullptr\s*;\s*([A-Za-z_][A-Za-z_0-9]*)\s*=\s*([A-Za-z_][A-Za-z_0-9]*)\s*\)\s*\{`)
	cppListBranch    = regexp.MustCompile(`[{}]|\b(?:if|else|switch|for|while|do|try|catch|break|continue|return|goto|throw)\b`)
)

type cppListTarget struct {
	contract                 CPPListContract
	loop, freeStart, freeEnd int
	cursor                   string
}

func cppListSnapshot(snapshot string, functions []Function) (string, error) {
	for _, token := range cppBorrowComments.FindAllString(snapshot, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppListDirective.MatchString(strings.TrimSpace(token[2:])) {
			return "", fmt.Errorf("declare @list and @drains either at the C++ import or in its native header")
		}
	}
	targets, err := cppListTargets(snapshot, functions)
	if err != nil {
		return "", err
	}
	var output strings.Builder
	start := 0
	for _, target := range targets {
		output.WriteString(snapshot[start:target.loop])
		fmt.Fprintf(&output, "/* @drains(%s) */ ", target.contract.Head)
		start = target.loop
	}
	output.WriteString(snapshot[start:])
	output.WriteString("\n// @koichiro file\n")
	for _, target := range targets {
		output.WriteString(target.contract.directive())
		output.WriteByte('\n')
	}
	return output.String(), nil
}

func (list CPPListContract) directive() string {
	return fmt.Sprintf("// @list %s { link: %s }", list.NodeType, list.Link)
}

func cppListTargets(source string, functions []Function) ([]cppListTarget, error) {
	selected := make(map[string]CPPListContract)
	for _, f := range functions {
		if f.CPPList == nil {
			continue
		}
		symbol := f.ForeignCPP.Symbol
		if previous, ok := selected[symbol]; ok && previous != *f.CPPList {
			return nil, fmt.Errorf("@list and @drains must agree for all annotated imports of %s", symbol)
		}
		selected[symbol] = *f.CPPList
	}
	code := maskCPPNativeTrivia(source)
	var targets []cppListTarget
	seen := make(map[string]bool)
	for _, match := range cppNativeDefinition.FindAllStringSubmatchIndex(code, -1) {
		symbol := code[match[2]:match[3]]
		list, ok := selected[symbol]
		if !ok {
			continue
		}
		if seen[symbol] {
			return nil, fmt.Errorf("@list and @drains require one native definition of %s", symbol)
		}
		seen[symbol] = true
		bodyStart := match[1]
		bodyEnd := cppNativeBodyEnd(code, bodyStart-1)
		if bodyEnd < 0 {
			return nil, fmt.Errorf("@list and @drains require a complete native definition of %s", symbol)
		}
		target, err := cppListTargetInBody(code[bodyStart:bodyEnd], bodyStart, list)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", symbol, err)
		}
		targets = append(targets, target)
	}
	if len(targets) != len(selected) {
		return nil, fmt.Errorf("@list and @drains require a named inline noexcept native definition")
	}
	return targets, nil
}

func cppListTargetInBody(body string, offset int, list CPPListContract) (cppListTarget, error) {
	node := regexp.QuoteMeta(list.NodeType)
	structure := regexp.MustCompile(`\bstruct\s+` + node + `\s*\{([^{}]*)\}\s*;`)
	matches := structure.FindAllStringSubmatch(body, -1)
	link := regexp.MustCompile(`(?:^|;)\s*(?:struct\s+)?` + node + `\s*\*\s*` + regexp.QuoteMeta(list.Link) + `\s*;`)
	if len(matches) != 1 || !link.MatchString(matches[0][1]) {
		return cppListTarget{}, fmt.Errorf("@list requires one local struct %s with self-link %s", list.NodeType, list.Link)
	}
	var target cppListTarget
	for _, match := range cppListFor.FindAllStringSubmatchIndex(body, -1) {
		cursor := body[match[2]:match[3]]
		if body[match[4]:match[5]] != list.Head || body[match[6]:match[7]] != cursor || body[match[8]:match[9]] != cursor {
			continue
		}
		if target.contract.Head != "" {
			return cppListTarget{}, fmt.Errorf("@drains(%s) matches more than one native loop", list.Head)
		}
		before := strings.TrimSpace(body[:match[0]])
		if strings.Count(before, "{") != strings.Count(before, "}") ||
			(before != "" && !strings.HasSuffix(before, ";") && !strings.HasSuffix(before, "}")) {
			return cppListTarget{}, fmt.Errorf("@drains(%s) requires a loop at native function scope", list.Head)
		}
		next := body[match[10]:match[11]]
		end := cppNativeBodyEnd(body, match[1]-1)
		if end < 0 {
			return cppListTarget{}, fmt.Errorf("@drains(%s) requires a complete loop body", list.Head)
		}
		loop := body[match[1]:end]
		if cppListBranch.MatchString(loop) {
			return cppListTarget{}, fmt.Errorf("@drains(%s) requires a straight-line loop body with an unconditional release", list.Head)
		}
		saveLink := regexp.MustCompile(`(?m)^[ \t]*` + next + `[ \t]*=[ \t]*` + cursor + `[ \t]*->[ \t]*` + regexp.QuoteMeta(list.Link) + `[ \t]*;`)
		release := regexp.MustCompile(`(?m)^[ \t]*((?:std::)?free[ \t]*\([ \t]*` + cursor + `[ \t]*\)[ \t]*;)`)
		saves := saveLink.FindAllStringIndex(loop, -1)
		frees := release.FindAllStringSubmatchIndex(loop, -1)
		if next == cursor || next == list.Head || cursor == list.Head ||
			len(saves) != 1 || len(frees) != 1 || saves[0][1] > frees[0][2] {
			return cppListTarget{}, fmt.Errorf("@drains(%s) requires saving %s before one free(%s)", list.Head, list.Link, cursor)
		}
		if strings.TrimSpace(loop[:saves[0][0]]) != "" || strings.TrimSpace(loop[frees[0][3]:]) != "" ||
			!cppListScalarFolds(loop[saves[0][1]:frees[0][0]], before, matches[0][1], cursor) {
			return cppListTarget{}, fmt.Errorf("@drains(%s) permits only scalar accumulation between saving the link and releasing the node", list.Head)
		}
		target = cppListTarget{
			contract: list, loop: offset + match[0], cursor: cursor,
			freeStart: offset + match[1] + frees[0][2],
			freeEnd:   offset + match[1] + frees[0][3],
		}
	}
	if target.contract.Head == "" {
		return cppListTarget{}, fmt.Errorf("@drains(%s) requires a native for loop starting at that head", list.Head)
	}
	return target, nil
}

func cppListScalarFolds(code, before, fields, cursor string) bool {
	fold := regexp.MustCompile(`^([A-Za-z_][A-Za-z_0-9]*)\s*[+\-^&|*]=\s*` + regexp.QuoteMeta(cursor) +
		`\s*->\s*([A-Za-z_][A-Za-z_0-9]*)$`)
	for _, statement := range strings.Split(code, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		match := fold.FindStringSubmatch(statement)
		if len(match) == 0 {
			return false
		}
		local := regexp.MustCompile(`(?:^|[;}])\s*` + cppNativeFixedScalar + `\s+` + regexp.QuoteMeta(match[1]) + `\s*=`)
		field := regexp.MustCompile(`(?:^|;)\s*` + cppNativeFixedScalar + `\s+` + regexp.QuoteMeta(match[2]) + `\s*;`)
		if !local.MatchString(before) || !field.MatchString(fields) {
			return false
		}
	}
	return true
}
