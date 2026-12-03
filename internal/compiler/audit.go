package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

type auditor struct {
	fset          *token.FileSet
	info          *types.Info
	ds            []Diagnostic
	p1            bool
	targetProfile *TargetProfile
	localFuncs    map[*types.Var]*ast.FuncLit
}

func auditPackageP1(fset *token.FileSet, files []*ast.File, info *types.Info, targetProfile *TargetProfile) []Diagnostic {
	a := &auditor{fset: fset, info: info, p1: true, targetProfile: targetProfile, localFuncs: make(map[*types.Var]*ast.FuncLit)}
	for _, file := range files {
		for _, decl := range file.Decls {
			a.decl(decl, true)
		}
	}
	return a.ds
}

func auditPackage(fset *token.FileSet, files []*ast.File, info *types.Info, targetProfile *TargetProfile) []Diagnostic {
	a := &auditor{fset: fset, info: info, targetProfile: targetProfile, localFuncs: make(map[*types.Var]*ast.FuncLit)}
	for _, file := range files {
		for _, decl := range file.Decls {
			a.decl(decl, true)
		}
	}
	return a.ds
}

func (a *auditor) reject(pos token.Pos, format string, args ...any) {
	a.ds = append(a.ds, diagnosticAt(a.fset, pos, fmt.Sprintf(format, args...)))
}

func (a *auditor) decl(decl ast.Decl, packageLevel bool) {
	switch node := decl.(type) {
	case *ast.GenDecl:
		if node.Tok == token.IMPORT {
			return
		}
		for _, raw := range node.Specs {
			switch spec := raw.(type) {
			case *ast.TypeSpec:
				if spec.TypeParams != nil {
					a.reject(spec.TypeParams.Pos(), "generics are outside P0")
				}
				a.typeExpr(spec.Type)
			case *ast.ValueSpec:
				if spec.Type != nil {
					a.typeExpr(spec.Type)
				}
				for _, name := range spec.Names {
					obj := a.info.Defs[name]
					if obj != nil {
						_, untypedConst := obj.(*types.Const)
						if !untypedConst && !a.acceptedType(obj.Type()) {
							a.reject(name.Pos(), "declaration has type %s, which is outside P0", types.TypeString(obj.Type(), nil))
						}
					}
				}
				for _, value := range spec.Values {
					a.expr(value)
					if packageLevel && node.Tok == token.VAR && a.info.Types[value].Value == nil {
						a.reject(value.Pos(), "package variables require a P0 constant initializer")
					}
				}
				if packageLevel && node.Tok == token.VAR && len(spec.Values) == 0 {
					a.reject(spec.Pos(), "package variables require a P0 constant initializer")
				}
			default:
				a.reject(raw.Pos(), "declaration is outside P0")
			}
		}
	case *ast.FuncDecl:
		if node.Type.TypeParams != nil {
			a.reject(node.Type.TypeParams.Pos(), "generics are outside P0")
		}
		if node.Recv != nil {
			for _, field := range node.Recv.List {
				a.typeExpr(field.Type)
			}
		}
		a.fieldList(node.Type.Params)
		a.fieldList(node.Type.Results)
		if node.Type.Params != nil && node.Type.Params.NumFields() > 0 {
			last := node.Type.Params.List[len(node.Type.Params.List)-1]
			if _, ok := last.Type.(*ast.Ellipsis); ok {
				a.reject(last.Pos(), "variadic functions are outside P0")
			}
		}
		if node.Body != nil {
			a.block(node.Body)
		}
	default:
		a.reject(decl.Pos(), "declaration is outside P0")
	}
}

func (a *auditor) fieldList(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		a.typeExpr(field.Type)
	}
}

func (a *auditor) typeExpr(expr ast.Expr) {
	switch node := expr.(type) {
	case *ast.Ident:
		if !a.acceptedType(a.info.TypeOf(node)) {
			a.reject(node.Pos(), "type %s is outside P0", node.Name)
		}
	case *ast.ParenExpr:
		a.typeExpr(node.X)
	case *ast.ArrayType:
		if node.Len == nil {
			if !a.p1 {
				a.reject(node.Pos(), "slices are outside P0")
				return
			}
			if a.acceptedType(a.info.TypeOf(node)) {
				a.typeExpr(node.Elt)
				return
			}
			a.reject(node.Pos(), "only hosted []byte and []rune slices are available in P1")
			return
		}
		a.expr(node.Len)
		a.typeExpr(node.Elt)
	case *ast.StructType:
		for _, field := range node.Fields.List {
			if len(field.Names) == 0 {
				a.reject(field.Pos(), "embedded fields are outside P0")
			}
			if field.Tag != nil {
				a.reject(field.Tag.Pos(), "struct tags are outside P0")
			}
			a.typeExpr(field.Type)
		}
	case *ast.SelectorExpr:
		if _, ok := a.info.ObjectOf(node.Sel).(*types.TypeName); !ok || !a.acceptedType(a.info.TypeOf(node)) {
			a.reject(node.Pos(), "imported type is outside P0")
		}
	case *ast.StarExpr:
		if !a.p1 {
			a.reject(node.Pos(), "pointers are outside P0")
		} else if !a.acceptedType(a.info.TypeOf(node)) {
			a.reject(node.Pos(), "pointers require a named P1 struct and ownership metadata")
		}
	case *ast.InterfaceType:
		a.reject(node.Pos(), "interfaces are outside P0")
	case *ast.MapType:
		if !a.p1 {
			a.reject(node.Pos(), "maps are outside P0")
		} else if !a.acceptedType(a.info.TypeOf(node)) {
			a.reject(node.Pos(), "P1 maps require scalar or fixed-array keys and scalar values")
		} else {
			a.typeExpr(node.Key)
			a.typeExpr(node.Value)
		}
	case *ast.ChanType:
		a.reject(node.Pos(), "channels are outside P0")
	case *ast.FuncType:
		a.reject(node.Pos(), "function values are outside P0")
	case *ast.IndexExpr, *ast.IndexListExpr:
		a.reject(node.Pos(), "generic instantiation is outside P0")
	case *ast.Ellipsis:
		a.reject(node.Pos(), "variadics are outside P0")
	default:
		a.reject(expr.Pos(), "type syntax %T is outside P0", expr)
	}
}

func (a *auditor) acceptedType(t types.Type) bool {
	if acceptedType(t) {
		return true
	}
	if !a.p1 || t == nil {
		return false
	}
	unalias := types.Unalias(t)
	if basic, ok := unalias.(*types.Basic); ok && basic.Kind() == types.UntypedNil {
		return true
	}
	switch typed := unalias.(type) {
	case *types.Pointer:
		if array, ok := underlyingArray(typed.Elem()); ok {
			basic, basicOK := underlyingType(array.Elem()).(*types.Basic)
			return basicOK && basic.Kind() == types.Uint8
		}
		named, ok := types.Unalias(typed.Elem()).(*types.Named)
		if !ok {
			return false
		}
		_, ok = named.Underlying().(*types.Struct)
		return ok
	case *types.Named:
		return a.acceptedType(typed.Underlying())
	case *types.Struct:
		for i := 0; i < typed.NumFields(); i++ {
			if !a.acceptedType(typed.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return a.acceptedType(typed.Elem())
	case *types.Slice:
		basic, ok := types.Unalias(typed.Elem()).(*types.Basic)
		return ok && (basic.Kind() == types.Uint8 || basic.Kind() == types.Int32 && a.targetProfile == nil)
	case *types.Map:
		return acceptedMapKey(typed.Key()) && acceptedMapValue(typed.Elem())
	case *types.Tuple:
		for i := 0; i < typed.Len(); i++ {
			if !a.acceptedType(typed.At(i).Type()) {
				return false
			}
		}
		return true
	}
	return false
}

func isByteSliceType(t types.Type) bool {
	slice, ok := underlyingType(t).(*types.Slice)
	if !ok {
		return false
	}
	basic, ok := underlyingType(slice.Elem()).(*types.Basic)
	return ok && basic.Kind() == types.Uint8
}

func isRuneSliceType(t types.Type) bool {
	slice, ok := underlyingType(t).(*types.Slice)
	if !ok {
		return false
	}
	basic, ok := underlyingType(slice.Elem()).(*types.Basic)
	return ok && basic.Kind() == types.Int32
}

func acceptedMapKey(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return acceptedMapKey(named.Underlying())
	}
	if array, ok := types.Unalias(t).(*types.Array); ok {
		return acceptedMapKey(array.Elem())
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

func acceptedMapValue(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return acceptedMapValue(named.Underlying())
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

func acceptedType(t types.Type) bool {
	if t == nil {
		return false
	}
	switch typed := t.(type) {
	case *types.Basic:
		if typed.Info()&types.IsUntyped != 0 {
			return typed.Kind() != types.UntypedNil
		}
		switch typed.Kind() {
		case types.Bool, types.Int8, types.Int16, types.Int32, types.Int64,
			types.Uint8, types.Uint16, types.Uint32, types.Uint64,
			types.Float32, types.Float64, types.String:
			return true
		}
	case *types.Array:
		return acceptedType(typed.Elem())
	case *types.Struct:
		for i := 0; i < typed.NumFields(); i++ {
			if !acceptedType(typed.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Named:
		return acceptedType(typed.Underlying())
	case *types.Alias:
		return acceptedType(types.Unalias(typed))
	case *types.Tuple:
		for i := 0; i < typed.Len(); i++ {
			if !acceptedType(typed.At(i).Type()) {
				return false
			}
		}
		return true
	}
	return false
}

func (a *auditor) block(block *ast.BlockStmt) {
	for _, stmt := range block.List {
		a.stmt(stmt)
	}
}

func (a *auditor) stmt(stmt ast.Stmt) {
	switch node := stmt.(type) {
	case *ast.BlockStmt:
		a.block(node)
	case *ast.DeclStmt:
		a.decl(node.Decl, false)
	case *ast.AssignStmt:
		a.registerLocalFunctions(node)
		for _, expr := range node.Lhs {
			a.expr(expr)
		}
		for _, expr := range node.Rhs {
			a.expr(expr)
		}
	case *ast.ReturnStmt:
		for _, expr := range node.Results {
			a.expr(expr)
		}
	case *ast.IfStmt:
		if node.Init != nil {
			a.stmt(node.Init)
		}
		a.expr(node.Cond)
		a.block(node.Body)
		if node.Else != nil {
			a.stmt(node.Else)
		}
	case *ast.ForStmt:
		if node.Init != nil {
			a.stmt(node.Init)
		}
		if node.Cond != nil {
			a.expr(node.Cond)
		}
		if node.Post != nil {
			a.stmt(node.Post)
		}
		a.block(node.Body)
	case *ast.BranchStmt:
		if node.Label != nil {
			if node.Tok != token.BREAK && node.Tok != token.CONTINUE {
				a.reject(node.Pos(), "%s with a label is outside P0; only labeled break and continue are supported", node.Tok)
			}
		} else if node.Tok != token.BREAK && node.Tok != token.CONTINUE {
			a.reject(node.Pos(), "%s is outside P0", node.Tok)
		}
	case *ast.ExprStmt:
		if _, ok := node.X.(*ast.CallExpr); !ok {
			a.reject(node.Pos(), "only function or method calls may be expression statements in P0")
		}
		a.expr(node.X)
	case *ast.EmptyStmt:
	case *ast.IncDecStmt:
		a.expr(node.X)
	case *ast.RangeStmt:
		rangedType := a.info.TypeOf(node.X)
		if mapped, ok := underlyingType(rangedType).(*types.Map); ok {
			if !a.p1 {
				a.reject(node.Pos(), "range is outside P0")
				return
			}
			if !acceptedMapKey(mapped.Key()) || !acceptedMapValue(mapped.Elem()) {
				a.reject(node.Pos(), "P1 range requires a supported bounded map")
				return
			}
			if node.Key != nil && node.Tok != token.DEFINE && node.Tok != token.ASSIGN {
				a.reject(node.Pos(), "P1 map range requires := or = iteration variables")
			}
			for _, target := range []ast.Expr{node.Key, node.Value} {
				if target == nil {
					continue
				}
				if _, identifier := target.(*ast.Ident); !identifier {
					a.reject(target.Pos(), "P1 map range currently requires identifier iteration targets")
				}
			}
			a.expr(node.X)
			a.readOnlyMapRangeBody(node.Body)
			a.block(node.Body)
			return
		}
		if sliced, ok := underlyingType(rangedType).(*types.Slice); ok {
			if !a.p1 || !a.acceptedType(rangedType) || !a.acceptedType(sliced.Elem()) {
				a.reject(node.Pos(), "range is outside P0")
				return
			}
			if node.Key != nil {
				key, identifier := node.Key.(*ast.Ident)
				if !identifier || key.Name != "_" {
					a.reject(node.Key.Pos(), "byte-slice range index has machine type int outside the current profile; use _")
				}
				if node.Tok != token.DEFINE && node.Tok != token.ASSIGN {
					a.reject(node.Pos(), "byte-slice range requires := or = iteration variables")
				}
			}
			if node.Value != nil {
				if _, identifier := node.Value.(*ast.Ident); !identifier {
					a.reject(node.Value.Pos(), "byte-slice range currently requires an identifier value target")
				}
			}
			a.expr(node.X)
			a.block(node.Body)
			return
		}
		if isStringType(rangedType) {
			if node.Key != nil {
				key, identifier := node.Key.(*ast.Ident)
				if !identifier || key.Name != "_" {
					a.reject(node.Key.Pos(), "string range index has machine type int outside the current profile; use _")
				}
				if node.Tok != token.DEFINE && node.Tok != token.ASSIGN {
					a.reject(node.Pos(), "string range requires := or = iteration variables")
				}
			}
			if node.Value != nil {
				if _, identifier := node.Value.(*ast.Ident); !identifier {
					a.reject(node.Value.Pos(), "string range currently requires an identifier rune target")
				}
			}
			a.expr(node.X)
			a.block(node.Body)
			return
		}
		array, arrayValue := underlyingArray(rangedType)
		if !arrayValue {
			array, arrayValue = underlyingArrayPointer(rangedType)
		}
		if !arrayValue || !a.acceptedType(rangedType) {
			a.reject(node.Pos(), "range is outside P0")
			return
		}
		if node.Key != nil {
			key, identifier := node.Key.(*ast.Ident)
			if !identifier || key.Name != "_" {
				a.reject(node.Key.Pos(), "fixed-array range index has machine type int outside the current profile; use _")
			}
			if node.Tok != token.DEFINE && node.Tok != token.ASSIGN {
				a.reject(node.Pos(), "fixed-array range requires := or = iteration variables")
			}
		}
		if node.Value != nil {
			if _, identifier := node.Value.(*ast.Ident); !identifier {
				a.reject(node.Value.Pos(), "fixed-array range currently requires an identifier value target")
			}
		}
		if !a.acceptedType(array.Elem()) {
			a.reject(node.Pos(), "fixed-array range requires a supported element type")
			return
		}
		a.expr(node.X)
		a.block(node.Body)
	case *ast.SwitchStmt:
		a.switchStmt(node)
	case *ast.TypeSwitchStmt:
		a.reject(node.Pos(), "type switch is outside P0")
	case *ast.GoStmt:
		a.reject(node.Pos(), "goroutines are outside P0")
	case *ast.DeferStmt:
		a.reject(node.Pos(), "defer is outside P0")
	case *ast.SelectStmt:
		a.reject(node.Pos(), "select is outside P0")
	case *ast.LabeledStmt:
		switch node.Stmt.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt:
			a.stmt(node.Stmt)
		default:
			a.reject(node.Pos(), "labels are supported only on for, range, and expression switch statements")
		}
	case *ast.SendStmt:
		a.reject(node.Pos(), "channel sends are outside P0")
	default:
		a.reject(stmt.Pos(), "statement %T is outside P0", stmt)
	}
}

func (a *auditor) switchStmt(node *ast.SwitchStmt) {
	if node.Init != nil {
		a.stmt(node.Init)
	}
	if node.Tag != nil {
		a.expr(node.Tag)
	}
	for _, raw := range node.Body.List {
		clause, ok := raw.(*ast.CaseClause)
		if !ok {
			a.reject(raw.Pos(), "switch clause %T is outside P0", raw)
			continue
		}
		for _, condition := range clause.List {
			a.expr(condition)
		}
		for index, statement := range clause.Body {
			branch, isBranch := statement.(*ast.BranchStmt)
			if isBranch && branch.Tok == token.FALLTHROUGH {
				if branch.Label != nil || index != len(clause.Body)-1 {
					a.reject(branch.Pos(), "fallthrough must be the final statement of a switch clause")
				}
				continue
			}
			a.stmt(statement)
		}
	}
}

func (a *auditor) readOnlyMapRangeBody(body *ast.BlockStmt) {
	ast.Inspect(body, func(raw ast.Node) bool {
		switch node := raw.(type) {
		case *ast.RangeStmt:
			// A nested range is audited separately by block/stmt.
			return false
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				index, ok := lhs.(*ast.IndexExpr)
				if !ok {
					continue
				}
				if _, mapped := underlyingType(a.info.TypeOf(index.X)).(*types.Map); mapped {
					a.reject(lhs.Pos(), "P1 map range body must not mutate a map")
				}
			}
		case *ast.CallExpr:
			if id, ok := node.Fun.(*ast.Ident); ok {
				if builtin, ok := a.info.Uses[id].(*types.Builtin); ok {
					if builtin.Name() == "delete" || builtin.Name() == "clear" {
						a.reject(node.Pos(), "P1 map range body must not mutate a map")
					}
					return true
				}
				if _, conversion := a.info.Uses[id].(*types.TypeName); conversion {
					return true
				}
			}
			if signature, _ := a.info.TypeOf(node.Fun).Underlying().(*types.Signature); signature != nil {
				a.reject(node.Pos(), "P1 map range body cannot call functions because aliases may mutate the iterated map")
			}
		}
		return true
	})
}

func (a *auditor) expr(expr ast.Expr) {
	if expr == nil {
		return
	}
	switch node := expr.(type) {
	case *ast.BasicLit:
		// Rune literals are integer constants in Go. The type checker has already
		// validated escapes and Unicode scalar values, so emission can use the
		// exact constant value instead of relying on Nim's byte-sized char type.
	case *ast.Ident:
		if node.Name == "nil" {
			if !a.p1 {
				a.reject(node.Pos(), "nil is outside P0")
			}
		}
		if _, ok := a.info.ObjectOf(node).(*types.Func); ok {
			a.reject(node.Pos(), "function values are outside P0; call the function directly")
		}
		if variable, ok := a.info.Uses[node].(*types.Var); ok {
			if _, signature := variable.Type().Underlying().(*types.Signature); signature {
				a.reject(node.Pos(), "local function literals may only be called directly")
			}
		}
	case *ast.ParenExpr:
		a.expr(node.X)
	case *ast.SelectorExpr:
		if id, ok := node.X.(*ast.Ident); ok {
			if _, imported := a.info.Uses[id].(*types.PkgName); imported {
				if _, functionValue := a.info.ObjectOf(node.Sel).(*types.Func); functionValue {
					a.reject(node.Pos(), "function values are outside P0; call the imported function directly")
				}
				break
			}
		}
		if selection := a.info.Selections[node]; selection != nil && (selection.Kind() == types.MethodVal || selection.Kind() == types.MethodExpr) {
			a.reject(node.Pos(), "method values and method expressions are outside P0; call the method directly")
		}
		a.expr(node.X)
	case *ast.IndexExpr:
		a.expr(node.X)
		a.expr(node.Index)
	case *ast.UnaryExpr:
		switch node.Op {
		case token.ADD, token.SUB, token.NOT, token.XOR:
		default:
			a.reject(node.Pos(), "unary operator %s is outside P0", node.Op)
		}
		a.expr(node.X)
	case *ast.BinaryExpr:
		a.expr(node.X)
		a.expr(node.Y)
	case *ast.CallExpr:
		if node.Ellipsis.IsValid() {
			appendSpread := false
			if id, ok := node.Fun.(*ast.Ident); ok {
				builtin, ok := a.info.Uses[id].(*types.Builtin)
				appendSpread = ok && a.p1 && builtin.Name() == "append"
			}
			if !appendSpread {
				a.reject(node.Ellipsis, "variadic calls are outside P0")
			}
		}
		if _, sliceCopy := sliceToArrayCopy(a.info, node); sliceCopy {
			if !a.p1 {
				a.reject(node.Pos(), "slice-to-array conversion is available only in P1")
			}
			a.typeExpr(node.Fun)
			a.expr(node.Args[0])
			break
		}
		if _, sliceView := sliceToArrayView(a.info, node); sliceView {
			if !a.p1 {
				a.reject(node.Pos(), "slice-to-array pointer conversion is available only in P1")
			}
			a.expr(node.Args[0])
			break
		}
		if integerToStringConversion(a.info, node) && a.targetProfile != nil && a.info.Types[node].Value == nil {
			a.reject(node.Pos(), "strict target dynamic integer-to-string conversion requires fixed-arena string storage")
		}
		if byteSliceToStringConversion(a.info, node) {
			if !a.p1 {
				a.reject(node.Pos(), "byte-slice-to-string conversion is available only in P1")
			}
			if a.targetProfile != nil {
				a.reject(node.Pos(), "strict target byte-slice-to-string conversion requires fixed-arena string storage")
			}
		}
		if runeSliceToStringConversion(a.info, node) {
			if !a.p1 {
				a.reject(node.Pos(), "rune-slice-to-string conversion is available only in P1")
			}
			if a.targetProfile != nil {
				a.reject(node.Pos(), "strict target rune-slice-to-string conversion requires bounded rune storage and fixed-arena strings")
			}
		}
		builtinName := ""
		switch fun := node.Fun.(type) {
		case *ast.Ident:
			switch obj := a.info.Uses[fun].(type) {
			case *types.Builtin:
				builtinName = obj.Name()
				ordered := obj.Name() == "min" || obj.Name() == "max"
				stringLen := obj.Name() == "len" && len(node.Args) == 1 && isStringType(a.info.TypeOf(node.Args[0]))
				p1Builtin := a.p1 && (obj.Name() == "new" || obj.Name() == "make" || obj.Name() == "len" || obj.Name() == "cap" || obj.Name() == "delete" || obj.Name() == "clear" || obj.Name() == "copy" || obj.Name() == "append")
				if !ordered && !stringLen && !p1Builtin {
					a.reject(fun.Pos(), "builtin %s is outside the active profile", obj.Name())
				}
				if ordered && a.targetProfile != nil {
					if basic, ok := a.info.TypeOf(node).Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
						a.reject(fun.Pos(), "strict target %s over strings requires a configured string comparison bound", obj.Name())
					}
				}
			case *types.Var:
				if a.localFuncs[obj] == nil {
					a.reject(fun.Pos(), "function values are outside P0")
				}
			case *types.Func, *types.TypeName:
			default:
				a.reject(fun.Pos(), "call target is outside P0")
			}
		case *ast.SelectorExpr:
			if id, ok := fun.X.(*ast.Ident); ok {
				if _, imported := a.info.Uses[id].(*types.PkgName); imported {
					switch a.info.ObjectOf(fun.Sel).(type) {
					case *types.Func, *types.TypeName:
					default:
						a.reject(fun.Pos(), "imported call target is not a P0 function or accepted type conversion")
					}
					break
				}
			}
			selection := a.info.Selections[fun]
			if selection == nil || selection.Kind() != types.MethodVal {
				a.reject(fun.Pos(), "only direct P0 method calls are accepted")
			} else {
				a.expr(fun.X)
			}
		default:
			a.reject(node.Fun.Pos(), "function values are outside P0; call a declared function directly")
		}
		for index, arg := range node.Args {
			if builtinName == "make" && index == 0 {
				a.typeExpr(arg)
			} else {
				a.expr(arg)
			}
		}
		if builtinName == "make" {
			a.auditTargetMake(node)
		}
		if builtinName == "copy" {
			a.auditByteSliceCopy(node)
		}
		if builtinName == "append" {
			a.auditByteSliceAppend(node)
		}
	case *ast.CompositeLit:
		a.compositeLiteral(node)
	case *ast.FuncLit:
		a.localFuncLiteral(node)
	case *ast.SliceExpr:
		if isStringType(a.info.TypeOf(node.X)) && node.Max == nil {
			if a.targetProfile != nil {
				a.reject(node.Pos(), "strict target string slicing requires a configured maximum byte length")
			}
			a.expr(node.X)
			a.expr(node.Low)
			a.expr(node.High)
		} else if !a.p1 || !a.acceptedType(a.info.TypeOf(node)) {
			a.reject(node.Pos(), "only hosted []byte and []rune slicing is available in P1")
		} else {
			a.expr(node.X)
			a.expr(node.Low)
			a.expr(node.High)
			a.expr(node.Max)
		}
	case *ast.TypeAssertExpr:
		a.reject(node.Pos(), "type assertions are outside P0")
	case *ast.StarExpr:
		if a.p1 {
			a.reject(node.Pos(), "explicit pointer dereference is outside the current P1 lowering; select mapped fields instead")
		} else {
			a.reject(node.Pos(), "pointer dereference is outside P0")
		}
	case *ast.KeyValueExpr:
		a.reject(node.Pos(), "composite literals are outside P0")
	default:
		a.reject(expr.Pos(), "expression %T is outside P0", expr)
	}

	if tv, ok := a.info.Types[expr]; ok && tv.Type != nil {
		if _, isSignature := tv.Type.(*types.Signature); isSignature {
			return
		}
		if tv.Value != nil {
			if basic, ok := tv.Type.(*types.Basic); ok && (basic.Kind() == types.Int || basic.Kind() == types.Uint) {
				return
			}
		}
		if call, ok := expr.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok {
				if builtin, ok := a.info.Uses[id].(*types.Builtin); ok {
					p1Transient := a.p1 && (builtin.Name() == "len" || builtin.Name() == "cap" || builtin.Name() == "copy")
					stringLen := builtin.Name() == "len" && len(call.Args) == 1 && isStringType(a.info.TypeOf(call.Args[0]))
					if p1Transient || stringLen {
						return
					}
				}
			}
		}
		if !a.acceptedType(tv.Type) {
			a.reject(expr.Pos(), "expression has type %s, which is outside P0", types.TypeString(tv.Type, nil))
		}
	}
}

func (a *auditor) compositeLiteral(node *ast.CompositeLit) {
	_, array := underlyingArray(a.info.TypeOf(node))
	_, slice := underlyingType(a.info.TypeOf(node)).(*types.Slice)
	if !array && (!a.p1 || !slice || !isByteSliceType(a.info.TypeOf(node))) {
		a.reject(node.Pos(), "only fixed-array composite literals are available; initialize other values by assignment")
		return
	}
	if slice && a.targetProfile != nil {
		length, valid := compositeLiteralLength(a.info, node)
		if !valid {
			a.reject(node.Pos(), "byte-slice literal indexes must be non-negative integer constants")
		} else if length > a.targetProfile.Memory.MaxSliceBytes {
			a.reject(node.Pos(), "byte-slice literal length %d exceeds target maxSliceBytes %d", length, a.targetProfile.Memory.MaxSliceBytes)
		}
	}
	if node.Type != nil {
		if arrayType, ok := node.Type.(*ast.ArrayType); ok {
			if _, inferred := arrayType.Len.(*ast.Ellipsis); inferred {
				a.typeExpr(arrayType.Elt)
			} else {
				a.typeExpr(node.Type)
			}
		} else {
			a.typeExpr(node.Type)
		}
	}
	for _, element := range node.Elts {
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			if _, valid := a.constantUint64(keyed.Key); !valid {
				a.reject(keyed.Key.Pos(), "fixed-array literal index must be a non-negative integer constant")
			}
			a.expr(keyed.Value)
			continue
		}
		a.expr(element)
	}
}

func compositeLiteralLength(info *types.Info, node *ast.CompositeLit) (uint64, bool) {
	var length uint64
	var next uint64
	for _, element := range node.Elts {
		index := next
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			value := info.Types[keyed.Key].Value
			constantIndex, valid := constant.Uint64Val(value)
			if !valid {
				return 0, false
			}
			index = constantIndex
		}
		if index == ^uint64(0) {
			return 0, false
		}
		next = index + 1
		if next > length {
			length = next
		}
	}
	return length, true
}

func underlyingArray(t types.Type) (*types.Array, bool) {
	if t == nil {
		return nil, false
	}
	array, ok := t.Underlying().(*types.Array)
	return array, ok
}

func sliceToArrayCopy(info *types.Info, call *ast.CallExpr) (*types.Array, bool) {
	if len(call.Args) != 1 {
		return nil, false
	}
	callable, ok := info.Types[call.Fun]
	if !ok || !callable.IsType() {
		return nil, false
	}
	target, ok := underlyingArray(info.TypeOf(call))
	if !ok {
		return nil, false
	}
	if _, ok := underlyingType(info.TypeOf(call.Args[0])).(*types.Slice); !ok {
		return nil, false
	}
	return target, true
}

func sliceToArrayView(info *types.Info, call *ast.CallExpr) (*types.Array, bool) {
	if len(call.Args) != 1 {
		return nil, false
	}
	callable, ok := info.Types[call.Fun]
	if !ok || !callable.IsType() {
		return nil, false
	}
	pointer, ok := underlyingType(info.TypeOf(call)).(*types.Pointer)
	if !ok {
		return nil, false
	}
	target, ok := underlyingArray(pointer.Elem())
	if !ok {
		return nil, false
	}
	if _, ok := underlyingType(info.TypeOf(call.Args[0])).(*types.Slice); !ok {
		return nil, false
	}
	return target, true
}

func underlyingArrayPointer(t types.Type) (*types.Array, bool) {
	pointer, ok := underlyingType(t).(*types.Pointer)
	if !ok {
		return nil, false
	}
	return underlyingArray(pointer.Elem())
}

func (a *auditor) registerLocalFunctions(node *ast.AssignStmt) {
	if node.Tok != token.DEFINE {
		return
	}
	if len(node.Lhs) != 1 || len(node.Rhs) != 1 {
		for _, rhs := range node.Rhs {
			if _, literal := rhs.(*ast.FuncLit); literal {
				a.reject(rhs.Pos(), "local function literal must be the sole value in a short declaration")
			}
		}
		return
	}
	for i, rhs := range node.Rhs {
		literal, ok := rhs.(*ast.FuncLit)
		if !ok {
			continue
		}
		id, ok := node.Lhs[i].(*ast.Ident)
		if !ok {
			continue
		}
		variable, _ := a.info.Defs[id].(*types.Var)
		if variable != nil {
			a.localFuncs[variable] = literal
		}
	}
}

func (a *auditor) localFuncLiteral(node *ast.FuncLit) {
	if a.targetProfile != nil {
		a.reject(node.Pos(), "strict target local function literals require a statically expanded operation bound")
	}
	a.fieldList(node.Type.Params)
	a.fieldList(node.Type.Results)
	if node.Type.Params != nil && node.Type.Params.NumFields() > 0 {
		last := node.Type.Params.List[len(node.Type.Params.List)-1]
		if _, variadic := last.Type.(*ast.Ellipsis); variadic {
			a.reject(last.Pos(), "variadic local function literals are outside P0")
		}
	}
	seen := make(map[types.Object]bool)
	ast.Inspect(node.Body, func(raw ast.Node) bool {
		id, ok := raw.(*ast.Ident)
		if !ok {
			return true
		}
		variable, ok := a.info.Uses[id].(*types.Var)
		if !ok || variable.IsField() || variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() {
			return true
		}
		if variable.Pos() >= node.Pos() && variable.Pos() <= node.End() {
			return true
		}
		if !seen[variable] {
			a.reject(id.Pos(), "local function literal captures %s; only noncapturing literals are supported", variable.Name())
			seen[variable] = true
		}
		return true
	})
	a.block(node.Body)
}

func (a *auditor) auditTargetMake(call *ast.CallExpr) {
	if a.targetProfile == nil || len(call.Args) < 2 {
		return
	}
	targetType := underlyingType(a.info.TypeOf(call.Args[0]))
	switch targetType.(type) {
	case *types.Map:
		if hint, ok := a.constantUint64(call.Args[1]); ok && hint > a.targetProfile.Memory.MaxMapEntries {
			a.reject(call.Args[1].Pos(), "map size hint %d exceeds target maxMapEntries %d", hint, a.targetProfile.Memory.MaxMapEntries)
		}
	case *types.Slice:
		capacityArg := call.Args[1]
		if len(call.Args) >= 3 {
			capacityArg = call.Args[2]
		}
		if capacity, ok := a.constantUint64(capacityArg); ok && capacity > a.targetProfile.Memory.MaxSliceBytes {
			a.reject(capacityArg.Pos(), "byte-slice capacity %d exceeds target maxSliceBytes %d", capacity, a.targetProfile.Memory.MaxSliceBytes)
		}
	}
}

func (a *auditor) auditByteSliceCopy(call *ast.CallExpr) {
	if !a.p1 || len(call.Args) != 2 {
		return
	}
	for index, argument := range call.Args {
		if index == 1 && isStringType(a.info.TypeOf(argument)) {
			continue
		}
		slice, ok := underlyingType(a.info.TypeOf(argument)).(*types.Slice)
		if !ok {
			a.reject(argument.Pos(), "P1 copy requires a []byte destination and a []byte or string source")
			continue
		}
		basic, ok := underlyingType(slice.Elem()).(*types.Basic)
		if !ok || basic.Kind() != types.Uint8 {
			a.reject(argument.Pos(), "P1 copy requires a []byte destination and a []byte or string source")
		}
	}
}

func (a *auditor) auditByteSliceAppend(call *ast.CallExpr) {
	if !a.p1 || len(call.Args) < 2 {
		return
	}
	slice, ok := underlyingType(a.info.TypeOf(call.Args[0])).(*types.Slice)
	if !ok {
		a.reject(call.Args[0].Pos(), "P1 append requires a []byte destination")
		return
	}
	basic, ok := underlyingType(slice.Elem()).(*types.Basic)
	if !ok || basic.Kind() != types.Uint8 {
		a.reject(call.Args[0].Pos(), "P1 append requires a []byte destination")
	}
	if call.Ellipsis.IsValid() {
		if isStringType(a.info.TypeOf(call.Args[1])) {
			return
		}
		source, ok := underlyingType(a.info.TypeOf(call.Args[1])).(*types.Slice)
		if !ok {
			a.reject(call.Args[1].Pos(), "P1 spread append requires a []byte or string source")
			return
		}
		basic, ok := underlyingType(source.Elem()).(*types.Basic)
		if !ok || basic.Kind() != types.Uint8 {
			a.reject(call.Args[1].Pos(), "P1 spread append requires a []byte or string source")
		}
	}
}

func (a *auditor) constantUint64(expr ast.Expr) (uint64, bool) {
	value := a.info.Types[expr].Value
	if value == nil || value.Kind() != constant.Int {
		return 0, false
	}
	result, exact := constant.Uint64Val(value)
	return result, exact
}

func underlyingType(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	return types.Unalias(t).Underlying()
}

func isStringType(t types.Type) bool {
	basic, ok := underlyingType(t).(*types.Basic)
	return ok && basic.Info()&types.IsString != 0
}

func integerToStringConversion(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 || !isStringType(info.TypeOf(call)) || !isInteger(info.TypeOf(call.Args[0])) {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	_, conversion := info.Uses[id].(*types.TypeName)
	return conversion
}

func byteSliceToStringConversion(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 || !isStringType(info.TypeOf(call)) || !isByteSliceType(info.TypeOf(call.Args[0])) {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	_, conversion := info.Uses[id].(*types.TypeName)
	return conversion
}

func runeSliceToStringConversion(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 || !isStringType(info.TypeOf(call)) || !isRuneSliceType(info.TypeOf(call.Args[0])) {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	_, conversion := info.Uses[id].(*types.TypeName)
	return conversion
}

func arrayLength(expr ast.Expr, info *types.Info) (int64, bool) {
	tv, ok := info.Types[expr]
	if !ok || tv.Value == nil {
		return 0, false
	}
	length, err := strconv.ParseInt(tv.Value.ExactString(), 10, 64)
	return length, err == nil
}
