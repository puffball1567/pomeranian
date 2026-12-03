package ownership

import (
	"fmt"
	"go/token"
	"go/types"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Diagnostic struct {
	Position token.Position
	Reason   string
}

func (d Diagnostic) Error() string {
	if d.Position.IsValid() {
		return fmt.Sprintf("%s:%d:%d: %s", d.Position.Filename, d.Position.Line, d.Position.Column, d.Reason)
	}
	return d.Reason
}

type Edge struct {
	From   string
	Field  string
	To     string
	Policy Policy
	pos    token.Pos
}

type Report struct {
	Edges         []Edge
	MaxOwnedDepth uint64
}

func Validate(fset *token.FileSet, pkg *types.Package, manifest Manifest) (Report, []Diagnostic) {
	validator := &validator{fset: fset, pkg: pkg, manifest: manifest}
	validator.types()
	validator.functions()
	validator.strongCycles()
	validator.report.MaxOwnedDepth = validator.maxOwnedDepth()
	sort.Slice(validator.report.Edges, func(i, j int) bool {
		a, b := validator.report.Edges[i], validator.report.Edges[j]
		if a.From != b.From {
			return a.From < b.From
		}
		return a.Field < b.Field
	})
	sort.SliceStable(validator.diagnostics, func(i, j int) bool {
		a, b := validator.diagnostics[i].Position, validator.diagnostics[j].Position
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}
		return a.Offset < b.Offset
	})
	return validator.report, validator.diagnostics
}

// maxOwnedDepth returns the longest possible synchronous destruction chain.
// Every package struct contributes one frame; only owned pointer edges extend
// the chain because weak edges do not release their targets.
func (v *validator) maxOwnedDepth() uint64 {
	graph := make(map[string][]string)
	var roots []string
	for _, name := range v.pkg.Scope().Names() {
		object, ok := v.pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		named, ok := types.Unalias(object.Type()).(*types.Named)
		if !ok {
			continue
		}
		if _, ok := named.Underlying().(*types.Struct); ok {
			roots = append(roots, name)
		}
	}
	for _, edge := range v.report.Edges {
		if edge.Policy == Owned {
			graph[edge.From] = append(graph[edge.From], edge.To)
		}
	}
	memo := make(map[string]uint64)
	state := make(map[string]uint8)
	var depth func(string) uint64
	depth = func(node string) uint64 {
		if state[node] == 2 {
			return memo[node]
		}
		if state[node] == 1 {
			// strongCycles has already emitted the source diagnostic.
			return ^uint64(0)
		}
		state[node] = 1
		result := uint64(1)
		for _, child := range graph[node] {
			childDepth := depth(child)
			if childDepth == ^uint64(0) {
				result = childDepth
				break
			}
			if childDepth+1 > result {
				result = childDepth + 1
			}
		}
		state[node] = 2
		memo[node] = result
		return result
	}
	var maximum uint64
	for _, root := range roots {
		if value := depth(root); value > maximum {
			maximum = value
		}
	}
	return maximum
}

type validator struct {
	fset        *token.FileSet
	pkg         *types.Package
	manifest    Manifest
	report      Report
	diagnostics []Diagnostic
	exports     map[string]string
}

var cIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var cKeywords = map[string]bool{
	"alignas": true, "alignof": true, "and": true, "and_eq": true, "asm": true,
	"auto": true, "break": true, "case": true, "char": true, "const": true, "continue": true,
	"bitand": true, "bitor": true, "bool": true, "catch": true, "char8_t": true, "char16_t": true,
	"char32_t": true, "class": true, "compl": true, "concept": true, "consteval": true,
	"constexpr": true, "constinit": true, "const_cast": true, "co_await": true, "co_return": true,
	"co_yield": true, "decltype": true, "delete": true, "dynamic_cast": true, "explicit": true,
	"export": true, "false": true, "friend": true,
	"default": true, "do": true, "double": true, "else": true, "enum": true, "extern": true,
	"float": true, "for": true, "goto": true, "if": true, "inline": true, "int": true,
	"long": true, "register": true, "restrict": true, "return": true, "short": true, "signed": true,
	"mutable": true, "namespace": true, "new": true, "noexcept": true, "not": true, "not_eq": true,
	"nullptr": true, "operator": true, "or": true, "or_eq": true, "private": true, "protected": true,
	"public": true, "reinterpret_cast": true, "requires": true,
	"sizeof": true, "static": true, "struct": true, "switch": true, "typedef": true, "union": true,
	"static_assert": true, "static_cast": true, "template": true, "this": true, "thread_local": true,
	"throw": true, "true": true, "try": true, "typeid": true, "typename": true, "using": true,
	"virtual": true, "wchar_t": true, "xor": true, "xor_eq": true,
	"unsigned": true, "void": true, "volatile": true, "while": true,
}

func (v *validator) reject(pos token.Pos, format string, args ...any) {
	v.diagnostics = append(v.diagnostics, Diagnostic{Position: v.fset.Position(pos), Reason: fmt.Sprintf(format, args...)})
}

func (v *validator) types() {
	seenTypes := make(map[string]bool)
	for _, name := range v.pkg.Scope().Names() {
		object, ok := v.pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		named, ok := types.Unalias(object.Type()).(*types.Named)
		if !ok {
			continue
		}
		structure, ok := named.Underlying().(*types.Struct)
		if !ok {
			continue
		}
		seenTypes[name] = true
		rule, hasRule := v.manifest.Types[name]
		if hasRule && rule.Export != nil {
			v.claimCSymbol(object.Pos(), rule.Export.Release, "release for "+name)
		}
		seenFields := make(map[string]bool)
		for i := 0; i < structure.NumFields(); i++ {
			field := structure.Field(i)
			target, pointer := pointerTarget(field.Type())
			slice := isManagedSlice(field.Type())
			mappedMap := isP1Map(field.Type())
			policy, mapped := rule.Fields[field.Name()]
			if mappedMap {
				seenFields[field.Name()] = true
				if !hasRule || !mapped {
					v.reject(field.Pos(), "map field %s.%s has no ownership policy", name, field.Name())
				} else if policy != Owned {
					v.reject(field.Pos(), "map field %s.%s requires owned policy, got %q", name, field.Name(), policy)
				}
				continue
			}
			if slice {
				seenFields[field.Name()] = true
				if !hasRule || !mapped {
					v.reject(field.Pos(), "byte-slice field %s.%s has no ownership policy", name, field.Name())
				} else if policy != Owned {
					v.reject(field.Pos(), "byte-slice field %s.%s requires owned policy, got %q", name, field.Name(), policy)
				}
				continue
			}
			if !pointer {
				if mapped {
					v.reject(field.Pos(), "ownership policy %q is attached to non-pointer field %s.%s", policy, name, field.Name())
				}
				continue
			}
			seenFields[field.Name()] = true
			if !hasRule || !mapped {
				v.reject(field.Pos(), "pointer field %s.%s has no ownership policy", name, field.Name())
				continue
			}
			if policy != Owned && policy != Weak {
				v.reject(field.Pos(), "pointer field %s.%s requires policy owned or weak, got %q", name, field.Name(), policy)
				continue
			}
			if target == nil {
				v.reject(field.Pos(), "pointer field %s.%s must target a named P1 struct", name, field.Name())
				continue
			}
			if _, ok := target.Underlying().(*types.Struct); !ok {
				v.reject(field.Pos(), "pointer field %s.%s targets non-struct type %s", name, field.Name(), target.Obj().Name())
				continue
			}
			if target.Obj().Pkg() != v.pkg {
				v.reject(field.Pos(), "pointer field %s.%s targets package %s; cross-package P1 ownership is not yet supported", name, field.Name(), target.Obj().Pkg().Path())
				continue
			}
			v.report.Edges = append(v.report.Edges, Edge{From: name, Field: field.Name(), To: target.Obj().Name(), Policy: policy, pos: field.Pos()})
		}
		if hasRule {
			for field := range rule.Fields {
				if !seenFields[field] {
					v.reject(object.Pos(), "ownership manifest names missing pointer field %s.%s", name, field)
				}
			}
		}
	}
	for name := range v.manifest.Types {
		if !seenTypes[name] {
			v.reject(token.NoPos, "ownership manifest names missing struct type %s", name)
		}
	}
}

func pointerTarget(t types.Type) (*types.Named, bool) {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil, false
	}
	named, _ := types.Unalias(pointer.Elem()).(*types.Named)
	return named, true
}

func (v *validator) functions() {
	seen := make(map[string]bool)
	for _, name := range v.pkg.Scope().Names() {
		switch object := v.pkg.Scope().Lookup(name).(type) {
		case *types.Func:
			v.function(name, object, seen)
		case *types.TypeName:
			named, ok := types.Unalias(object.Type()).(*types.Named)
			if !ok {
				continue
			}
			methodSet := types.NewMethodSet(types.NewPointer(named))
			for i := 0; i < methodSet.Len(); i++ {
				method := methodSet.At(i).Obj().(*types.Func)
				v.function(name+"."+method.Name(), method, seen)
			}
		}
	}
	for name := range v.manifest.Functions {
		if !seen[name] {
			v.reject(token.NoPos, "ownership manifest names missing function or method %s", name)
		}
	}
}

func (v *validator) function(name string, function *types.Func, seen map[string]bool) {
	signature := function.Type().(*types.Signature)
	needsRule := signatureHasPointers(signature)
	rule, mapped := v.manifest.Functions[name]
	if !needsRule && !mapped {
		return
	}
	seen[name] = true
	if needsRule && !mapped {
		v.reject(function.Pos(), "function %s uses pointers but has no ownership contract", name)
		return
	}
	if receiver := signature.Recv(); receiver != nil {
		if isPointer(receiver.Type()) {
			if rule.Receiver != Borrow && rule.Receiver != Transfer {
				v.reject(receiver.Pos(), "pointer receiver for %s requires borrow or transfer policy", name)
			}
		} else if rule.Receiver != "" {
			v.reject(receiver.Pos(), "non-pointer receiver for %s must not have an ownership policy", name)
		}
	} else if rule.Receiver != "" {
		v.reject(function.Pos(), "function %s has no receiver for policy %q", name, rule.Receiver)
	}

	validParams := make(map[string]bool)
	for i := 0; i < signature.Params().Len(); i++ {
		param := signature.Params().At(i)
		key := param.Name()
		if key == "" {
			key = strconv.Itoa(i)
		}
		validParams[key] = true
		policy, hasPolicy := rule.Params[key]
		pointer := isPointer(param.Type())
		slice := isManagedSlice(param.Type())
		mappedMap := isP1Map(param.Type())
		if pointer && (!hasPolicy || policy != Borrow && policy != Transfer) {
			v.reject(param.Pos(), "pointer parameter %s.%s requires borrow or transfer policy", name, key)
		}
		if slice && (!hasPolicy || policy != Borrow && policy != Copy && policy != Transfer) {
			v.reject(param.Pos(), "byte-slice parameter %s.%s requires borrow, copy, or transfer policy", name, key)
		}
		if mappedMap && (!hasPolicy || policy != Borrow && policy != Copy && policy != Transfer) {
			v.reject(param.Pos(), "map parameter %s.%s requires borrow, copy, or transfer policy", name, key)
		}
		if !pointer && !slice && !mappedMap && hasPolicy {
			v.reject(param.Pos(), "non-pointer parameter %s.%s must not have ownership policy %q", name, key, policy)
		}
	}
	for key := range rule.Params {
		if !validParams[key] {
			v.reject(function.Pos(), "ownership contract for %s names missing parameter %s", name, key)
		}
	}
	if rule.Foreign != nil {
		for _, key := range rule.Foreign.Retains {
			if !validParams[key] {
				v.reject(function.Pos(), "foreign contract for %s retains missing parameter %s", name, key)
				continue
			}
			policy := rule.Params[key]
			if policy == Borrow {
				v.reject(function.Pos(), "foreign function %s may retain borrowed parameter %s", name, key)
			} else if policy != Transfer {
				v.reject(function.Pos(), "foreign retained parameter %s.%s requires transfer policy", name, key)
			}
		}
	}
	if rule.Export != nil {
		v.export(name, function, signature, *rule.Export)
	}

	for i := 0; i < signature.Results().Len(); i++ {
		result := signature.Results().At(i)
		var policy Policy
		if i < len(rule.Results) {
			policy = rule.Results[i]
		}
		pointer := isPointer(result.Type())
		slice := isManagedSlice(result.Type())
		mappedMap := isP1Map(result.Type())
		if pointer && policy != Owned && policy != Borrow && policy != Weak {
			v.reject(result.Pos(), "pointer result %s[%d] requires owned, borrow, or weak policy", name, i)
		}
		if slice && policy != Owned {
			v.reject(result.Pos(), "byte-slice result %s[%d] requires owned policy", name, i)
		}
		if mappedMap && policy != Owned {
			v.reject(result.Pos(), "map result %s[%d] requires owned policy", name, i)
		}
		if !pointer && !slice && !mappedMap && policy != "" {
			v.reject(result.Pos(), "non-pointer result %s[%d] must not have ownership policy %q", name, i, policy)
		}
	}
	if len(rule.Results) > signature.Results().Len() {
		v.reject(function.Pos(), "ownership contract for %s has %d result policies for %d results", name, len(rule.Results), signature.Results().Len())
	}
}

func (v *validator) export(name string, function *types.Func, signature *types.Signature, rule ExportRule) {
	v.claimCSymbol(function.Pos(), rule.Name, name)
	if receiver := signature.Recv(); receiver != nil {
		target := pointerTargetNamed(receiver.Type())
		if target == nil {
			v.reject(receiver.Pos(), "C ABI export %s requires a pointer receiver backed by an opaque handle", name)
		} else if v.manifest.Types[target.Obj().Name()].Export == nil {
			v.reject(receiver.Pos(), "C ABI export %s receiver type %s has no opaque-handle release contract", name, target.Obj().Name())
		}
		if v.manifest.Functions[name].Receiver != Borrow {
			v.reject(receiver.Pos(), "C ABI export %s receiver requires borrow policy", name)
		}
		v.exportScalarParams(name, signature)
		v.exportScalarResults(name, function, signature)
		return
	}
	if signature.Results().Len() == 1 {
		if target := pointerTargetNamed(signature.Results().At(0).Type()); target != nil {
			if len(v.manifest.Functions[name].Results) == 0 || v.manifest.Functions[name].Results[0] != Owned {
				v.reject(signature.Results().At(0).Pos(), "C ABI constructor %s requires an owned result", name)
			}
			if v.manifest.Types[target.Obj().Name()].Export == nil {
				v.reject(signature.Results().At(0).Pos(), "C ABI constructor %s result type %s has no opaque-handle release contract", name, target.Obj().Name())
			}
			v.exportScalarParams(name, signature)
			return
		}
	}
	v.exportScalarParams(name, signature)
	v.exportScalarResults(name, function, signature)
}

func (v *validator) exportScalarParams(name string, signature *types.Signature) {
	for i := 0; i < signature.Params().Len(); i++ {
		param := signature.Params().At(i)
		if !isABIScalar(param.Type()) {
			v.reject(param.Pos(), "C ABI export %s parameter %s requires a built-in fixed-width scalar type", name, parameterKey(param, i))
		}
	}
}

func (v *validator) exportScalarResults(name string, function *types.Func, signature *types.Signature) {
	if signature.Results().Len() > 1 {
		v.reject(function.Pos(), "C ABI export %s has %d results; value-copy exports support at most one", name, signature.Results().Len())
	}
	for i := 0; i < signature.Results().Len(); i++ {
		if !isABIScalar(signature.Results().At(i).Type()) {
			v.reject(signature.Results().At(i).Pos(), "C ABI export %s result requires a built-in fixed-width scalar type", name)
		}
	}
}

func (v *validator) claimCSymbol(pos token.Pos, symbol, owner string) {
	if !cIdentifier.MatchString(symbol) {
		v.reject(pos, "C ABI export %s has invalid C symbol %q", owner, symbol)
		return
	}
	if reservedCIdentifier(symbol) {
		v.reject(pos, "C ABI export %s uses reserved C identifier %q", owner, symbol)
		return
	}
	if v.exports == nil {
		v.exports = make(map[string]string)
	}
	if previous := v.exports[symbol]; previous != "" {
		v.reject(pos, "C ABI symbol %q is already used by %s", symbol, previous)
		return
	}
	v.exports[symbol] = owner
}

func pointerTargetNamed(t types.Type) *types.Named {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil
	}
	named, _ := types.Unalias(pointer.Elem()).(*types.Named)
	return named
}

func reservedCIdentifier(name string) bool {
	if cKeywords[name] || strings.HasPrefix(name, "__") {
		return true
	}
	return len(name) > 1 && name[0] == '_' && name[1] >= 'A' && name[1] <= 'Z'
}

func parameterKey(param *types.Var, index int) string {
	if param.Name() != "" {
		return param.Name()
	}
	return strconv.Itoa(index)
}

func isABIScalar(t types.Type) bool {
	basic, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Bool, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Float32, types.Float64:
		return true
	}
	return false
}

func signatureHasPointers(signature *types.Signature) bool {
	if receiver := signature.Recv(); receiver != nil {
		if isPointer(receiver.Type()) {
			return true
		}
	}
	for _, tuple := range []*types.Tuple{signature.Params(), signature.Results()} {
		for i := 0; i < tuple.Len(); i++ {
			if isPointer(tuple.At(i).Type()) || isManagedSlice(tuple.At(i).Type()) || isP1Map(tuple.At(i).Type()) {
				return true
			}
		}
	}
	return false
}

func isPointer(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.Pointer)
	return ok
}

func isManagedSlice(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return isManagedSlice(named.Underlying())
	}
	slice, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return false
	}
	basic, ok := types.Unalias(slice.Elem()).(*types.Basic)
	return ok && (basic.Kind() == types.Uint8 || basic.Kind() == types.Int32)
}

func isP1Map(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return isP1Map(named.Underlying())
	}
	mapped, ok := types.Unalias(t).(*types.Map)
	if !ok {
		return false
	}
	return isMapKey(mapped.Key()) && isMapValue(mapped.Elem())
}

func isMapKey(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return isMapKey(named.Underlying())
	}
	if array, ok := types.Unalias(t).(*types.Array); ok {
		return isMapKey(array.Elem())
	}
	basic, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Bool, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.String:
		return true
	}
	return false
}

func isMapValue(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return isMapValue(named.Underlying())
	}
	basic, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Bool, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Float32, types.Float64, types.String:
		return true
	}
	return false
}

func (v *validator) strongCycles() {
	graph := make(map[string][]Edge)
	for _, edge := range v.report.Edges {
		if edge.Policy == Owned {
			graph[edge.From] = append(graph[edge.From], edge)
		}
	}
	state := make(map[string]uint8)
	var nodes []string
	var edges []Edge
	var visit func(string)
	visit = func(node string) {
		state[node] = 1
		nodes = append(nodes, node)
		for _, edge := range graph[node] {
			if state[edge.To] == 0 {
				edges = append(edges, edge)
				visit(edge.To)
				edges = edges[:len(edges)-1]
			} else if state[edge.To] == 1 {
				start := 0
				for nodes[start] != edge.To {
					start++
				}
				cycleEdges := append(append([]Edge(nil), edges[start:]...), edge)
				var path []string
				for _, item := range cycleEdges {
					path = append(path, item.From+"."+item.Field+"->"+item.To)
				}
				v.reject(edge.pos, "strong ownership cycle: %s", strings.Join(path, " -> "))
			}
		}
		nodes = nodes[:len(nodes)-1]
		state[node] = 2
	}
	var roots []string
	for node := range graph {
		roots = append(roots, node)
	}
	sort.Strings(roots)
	for _, node := range roots {
		if state[node] == 0 {
			visit(node)
		}
	}
}
