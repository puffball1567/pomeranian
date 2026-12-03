package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const freestandingIRVersion = 3

// FreestandingIRModule is a product- and backend-neutral inventory of the
// checked low-level program. F2a records this IR before Nim emission; F2b's
// scalar direct-C backend consumes its executable subset directly.
type FreestandingIRModule struct {
	Version     uint32                   `json:"version"`
	Package     string                   `json:"package"`
	Types       []FreestandingIRType     `json:"types"`
	Functions   []FreestandingIRFunction `json:"functions"`
	EntrySymbol string                   `json:"entrySymbol"`
}

type FreestandingIRType struct {
	Name           string `json:"name"`
	Representation string `json:"representation"`
}

type FreestandingIRValue struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
}

type FreestandingIRFunction struct {
	GoName           string                    `json:"goName"`
	Symbol           string                    `json:"symbol"`
	Parameters       []FreestandingIRValue     `json:"parameters"`
	Results          []FreestandingIRValue     `json:"results"`
	Operations       []FreestandingIROperation `json:"operations"`
	ReturnExpression *FreestandingIRExpression `json:"returnExpression,omitempty"`
	Body             []FreestandingIRStatement `json:"body,omitempty"`
}

// FreestandingIRStatement is the executable scalar statement subset of the
// F2b IR. Declarations, single-target assignments, conditionals, and a final
// return are represented explicitly; loops and switches remain inspection-only.
type FreestandingIRStatement struct {
	Code       string                    `json:"code"`
	Name       string                    `json:"name,omitempty"`
	Type       string                    `json:"type,omitempty"`
	Expression *FreestandingIRExpression `json:"expression,omitempty"`
	Condition  *FreestandingIRExpression `json:"condition,omitempty"`
	Then       []FreestandingIRStatement `json:"then,omitempty"`
	Else       []FreestandingIRStatement `json:"else,omitempty"`
	Body       []FreestandingIRStatement `json:"body,omitempty"`
}

// FreestandingIRExpression is the executable expression portion of the F2b
// IR, shared by the compact single-return form and structured statements.
type FreestandingIRExpression struct {
	Code      string                     `json:"code"`
	Type      string                     `json:"type"`
	Name      string                     `json:"name,omitempty"`
	Target    string                     `json:"target,omitempty"`
	Value     string                     `json:"value,omitempty"`
	Operator  string                     `json:"operator,omitempty"`
	Arguments []FreestandingIRExpression `json:"arguments,omitempty"`
}

type FreestandingIROperation struct {
	Code   string `json:"code"`
	Type   string `json:"type,omitempty"`
	Target string `json:"target,omitempty"`
	Value  string `json:"value,omitempty"`
}

type FreestandingIRSummary struct {
	Version        uint32 `json:"version"`
	Digest         string `json:"digest"`
	TypeCount      int    `json:"typeCount"`
	FunctionCount  int    `json:"functionCount"`
	OperationCount int    `json:"operationCount"`
	EntrySymbol    string `json:"entrySymbol"`
}

func lowerFreestandingIR(unit *sourcePackage, root *types.Package) (FreestandingIRModule, error) {
	module := FreestandingIRModule{
		Version: freestandingIRVersion,
		Package: root.Name(),
	}
	for _, file := range unit.files {
		for _, declaration := range file.Decls {
			switch declaration := declaration.(type) {
			case *ast.GenDecl:
				if declaration.Tok != token.TYPE {
					continue
				}
				for _, raw := range declaration.Specs {
					specification, ok := raw.(*ast.TypeSpec)
					if !ok {
						continue
					}
					object, _ := unit.info.Defs[specification.Name].(*types.TypeName)
					if object == nil {
						return FreestandingIRModule{}, fmt.Errorf("freestanding IR type %s is unresolved", specification.Name.Name)
					}
					module.Types = append(module.Types, FreestandingIRType{
						Name: object.Name(), Representation: freestandingIRTypeID(root, object.Type()),
					})
				}
			case *ast.FuncDecl:
				function, _ := unit.info.Defs[declaration.Name].(*types.Func)
				if function == nil {
					return FreestandingIRModule{}, fmt.Errorf("freestanding IR function %s is unresolved", declaration.Name.Name)
				}
				signature := function.Type().(*types.Signature)
				item := FreestandingIRFunction{
					GoName: function.Name(), Symbol: callableName(function),
					Parameters: []FreestandingIRValue{}, Results: []FreestandingIRValue{},
					Operations: []FreestandingIROperation{},
				}
				for index := 0; index < signature.Params().Len(); index++ {
					value := signature.Params().At(index)
					item.Parameters = append(item.Parameters, FreestandingIRValue{Name: value.Name(), Type: freestandingIRTypeID(root, value.Type())})
				}
				for index := 0; index < signature.Results().Len(); index++ {
					value := signature.Results().At(index)
					item.Results = append(item.Results, FreestandingIRValue{Name: value.Name(), Type: freestandingIRTypeID(root, value.Type())})
				}
				item.Operations = freestandingIROperations(root, unit.info, declaration.Body)
				item.ReturnExpression = freestandingIRReturnExpression(root, unit.info, declaration.Body)
				if item.ReturnExpression == nil {
					item.Body, _ = freestandingIRExecutableBody(root, unit.info, declaration.Body, signature)
				}
				module.Functions = append(module.Functions, item)
				if function.Name() == "Result" {
					module.EntrySymbol = item.Symbol
				}
			}
		}
	}
	if module.EntrySymbol == "" {
		return FreestandingIRModule{}, fmt.Errorf("freestanding IR entry Result is missing")
	}
	return module, nil
}

func freestandingIRExecutableBody(root *types.Package, info *types.Info, body *ast.BlockStmt, signature *types.Signature) ([]FreestandingIRStatement, bool) {
	if body == nil {
		return nil, false
	}
	nextTemporary := 0
	return freestandingIRStatementList(root, info, body.List, true, freestandingIRBindingNames(info, body, signature), &nextTemporary)
}

func freestandingIRStatementList(root *types.Package, info *types.Info, source []ast.Stmt, requireFinalReturn bool, names map[*types.Var]string, nextTemporary *int) ([]FreestandingIRStatement, bool) {
	if requireFinalReturn && len(source) == 0 {
		return nil, false
	}
	statements := make([]FreestandingIRStatement, 0, len(source))
	for index, raw := range source {
		switch statement := raw.(type) {
		case *ast.BlockStmt:
			body, ok := freestandingIRStatementList(root, info, statement.List, false, names, nextTemporary)
			if !ok {
				return nil, false
			}
			statements = append(statements, FreestandingIRStatement{Code: "block", Body: body})
		case *ast.DeclStmt:
			declaration, ok := statement.Decl.(*ast.GenDecl)
			if !ok || declaration.Tok != token.VAR {
				return nil, false
			}
			for _, rawSpec := range declaration.Specs {
				specification, ok := rawSpec.(*ast.ValueSpec)
				if !ok {
					return nil, false
				}
				lowered, ok := lowerFreestandingIRDeclaration(root, info, specification, names, nextTemporary)
				if !ok {
					return nil, false
				}
				statements = append(statements, lowered...)
			}
		case *ast.AssignStmt:
			if statement.Tok != token.DEFINE && statement.Tok != token.ASSIGN {
				if len(statement.Lhs) != 1 || len(statement.Rhs) != 1 {
					return nil, false
				}
				operand, ok := lowerFreestandingIRExpressionWithNames(root, info, statement.Rhs[0], names)
				if !ok {
					return nil, false
				}
				update, ok := lowerFreestandingIRUpdate(root, info, statement.Lhs[0], statement.Tok, operand, names)
				if !ok {
					return nil, false
				}
				statements = append(statements, update)
				continue
			}
			assignment, ok := lowerFreestandingIRAssignment(root, info, statement, names, nextTemporary)
			if !ok {
				return nil, false
			}
			statements = append(statements, assignment...)
		case *ast.IncDecStmt:
			one := FreestandingIRExpression{Code: "constant", Type: "const-int", Value: "1"}
			update, ok := lowerFreestandingIRUpdate(root, info, statement.X, statement.Tok, one, names)
			if !ok {
				return nil, false
			}
			statements = append(statements, update)
		case *ast.ReturnStmt:
			if index != len(source)-1 || len(statement.Results) != 1 {
				return nil, false
			}
			expression, ok := lowerFreestandingIRExpressionWithNames(root, info, statement.Results[0], names)
			if !ok {
				return nil, false
			}
			statements = append(statements, FreestandingIRStatement{Code: "return", Expression: &expression})
		case *ast.IfStmt:
			var initializer []FreestandingIRStatement
			if statement.Init != nil {
				var ok bool
				initializer, ok = freestandingIRStatementList(root, info, []ast.Stmt{statement.Init}, false, names, nextTemporary)
				if !ok {
					return nil, false
				}
			}
			condition, ok := lowerFreestandingIRExpressionWithNames(root, info, statement.Cond, names)
			if !ok {
				return nil, false
			}
			thenStatements, ok := freestandingIRStatementList(root, info, statement.Body.List, false, names, nextTemporary)
			if !ok {
				return nil, false
			}
			var elseStatements []FreestandingIRStatement
			if statement.Else != nil {
				var elseSource []ast.Stmt
				switch alternative := statement.Else.(type) {
				case *ast.BlockStmt:
					elseSource = alternative.List
				case *ast.IfStmt:
					// An else-if is evaluated only on the preceding false path.
					// Preserve that nesting instead of flattening conditions.
					elseSource = []ast.Stmt{alternative}
				default:
					return nil, false
				}
				elseStatements, ok = freestandingIRStatementList(root, info, elseSource, false, names, nextTemporary)
				if !ok {
					return nil, false
				}
			}
			conditional := FreestandingIRStatement{
				Code: "if", Condition: &condition, Then: thenStatements, Else: elseStatements,
			}
			if statement.Init != nil {
				statements = append(statements, FreestandingIRStatement{Code: "block", Body: append(initializer, conditional)})
			} else {
				statements = append(statements, conditional)
			}
		default:
			return nil, false
		}
	}
	if requireFinalReturn && !freestandingIRStatementsReturn(statements) {
		return nil, false
	}
	return statements, true
}

// Backends validate their own supported control flow; direct C still rejects
// branch returns and lexical blocks. Return, two returning branches, or a
// returning lexical block can terminate a statement sequence in this profile.
func freestandingIRStatementsReturn(statements []FreestandingIRStatement) bool {
	if len(statements) == 0 {
		return false
	}
	last := statements[len(statements)-1]
	if last.Code == "block" {
		return freestandingIRStatementsReturn(last.Body)
	}
	return last.Code == "return" || last.Code == "if" &&
		freestandingIRStatementsReturn(last.Then) && freestandingIRStatementsReturn(last.Else)
}

func freestandingIRReturnExpression(root *types.Package, info *types.Info, body *ast.BlockStmt) *FreestandingIRExpression {
	if body == nil || len(body.List) != 1 {
		return nil
	}
	statement, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(statement.Results) != 1 {
		return nil
	}
	expression, ok := lowerFreestandingIRExpression(root, info, statement.Results[0])
	if !ok {
		return nil
	}
	return &expression
}

func lowerFreestandingIRExpression(root *types.Package, info *types.Info, expression ast.Expr) (FreestandingIRExpression, bool) {
	return lowerFreestandingIRExpressionWithNames(root, info, expression, nil)
}

func lowerFreestandingIRExpressionWithNames(root *types.Package, info *types.Info, expression ast.Expr, names map[*types.Var]string) (FreestandingIRExpression, bool) {
	typed := FreestandingIRExpression{Type: freestandingIRTypeID(root, info.TypeOf(expression))}
	if _, ok := expression.(*ast.BinaryExpr); ok {
		if value := info.Types[expression].Value; value != nil {
			typed.Code = "constant"
			typed.Value = value.ExactString()
			return typed, true
		}
	}
	switch node := expression.(type) {
	case *ast.ParenExpr:
		return lowerFreestandingIRExpressionWithNames(root, info, node.X, names)
	case *ast.BasicLit:
		typed.Code = "constant"
		typed.Value = node.Value
		if value := info.Types[node].Value; value != nil {
			typed.Value = value.ExactString()
		}
		return typed, true
	case *ast.Ident:
		switch object := info.ObjectOf(node).(type) {
		case *types.Var:
			typed.Code = "variable"
			typed.Name = freestandingIRBindingName(object, names)
			return typed, true
		case *types.Const:
			typed.Code = "constant"
			typed.Value = object.Val().ExactString()
			return typed, true
		default:
			return FreestandingIRExpression{}, false
		}
	case *ast.BinaryExpr:
		left, leftOK := lowerFreestandingIRExpressionWithNames(root, info, node.X, names)
		right, rightOK := lowerFreestandingIRExpressionWithNames(root, info, node.Y, names)
		if !leftOK || !rightOK {
			return FreestandingIRExpression{}, false
		}
		typed.Code = "binary"
		typed.Operator = node.Op.String()
		typed.Arguments = []FreestandingIRExpression{left, right}
		return typed, true
	case *ast.UnaryExpr:
		operand, ok := lowerFreestandingIRExpressionWithNames(root, info, node.X, names)
		if !ok {
			return FreestandingIRExpression{}, false
		}
		typed.Code = "unary"
		typed.Operator = node.Op.String()
		typed.Arguments = []FreestandingIRExpression{operand}
		return typed, true
	case *ast.CallExpr:
		identifier, ok := node.Fun.(*ast.Ident)
		if !ok {
			return FreestandingIRExpression{}, false
		}
		for _, argument := range node.Args {
			lowered, ok := lowerFreestandingIRExpressionWithNames(root, info, argument, names)
			if !ok {
				return FreestandingIRExpression{}, false
			}
			typed.Arguments = append(typed.Arguments, lowered)
		}
		switch object := info.ObjectOf(identifier).(type) {
		case *types.TypeName:
			typed.Code = "convert"
			typed.Target = freestandingIRTypeID(root, object.Type())
		case *types.Func:
			typed.Code = "call"
			typed.Target = callableName(object)
		default:
			return FreestandingIRExpression{}, false
		}
		return typed, true
	default:
		return FreestandingIRExpression{}, false
	}
}

func freestandingIRTypeID(root *types.Package, typ types.Type) string {
	if typ == nil {
		return "none"
	}
	typ = types.Unalias(typ)
	if named, ok := typ.(*types.Named); ok {
		name := named.Obj().Name()
		if named.Obj().Pkg() != nil && named.Obj().Pkg() != root {
			name = named.Obj().Pkg().Path() + "." + name
		}
		return "named:" + name + "<" + freestandingIRTypeID(root, named.Underlying()) + ">"
	}
	switch value := typ.(type) {
	case *types.Basic:
		switch value.Kind() {
		case types.Bool:
			return "bool"
		case types.Int8:
			return "i8"
		case types.Int16:
			return "i16"
		case types.Int32:
			return "i32"
		case types.Int64:
			return "i64"
		case types.Uint8:
			return "u8"
		case types.Uint16:
			return "u16"
		case types.Uint32:
			return "u32"
		case types.Uint64:
			return "u64"
		case types.UntypedBool:
			return "const-bool"
		case types.UntypedInt, types.UntypedRune:
			return "const-int"
		default:
			return "unsupported:" + value.Name()
		}
	case *types.Array:
		return fmt.Sprintf("array:%d<%s>", value.Len(), freestandingIRTypeID(root, value.Elem()))
	case *types.Struct:
		fields := make([]string, 0, value.NumFields())
		for index := 0; index < value.NumFields(); index++ {
			field := value.Field(index)
			fields = append(fields, field.Name()+":"+freestandingIRTypeID(root, field.Type()))
		}
		return "struct:{" + strings.Join(fields, ";") + "}"
	default:
		return "unsupported:" + types.TypeString(typ, nil)
	}
}

func freestandingIROperations(root *types.Package, info *types.Info, body *ast.BlockStmt) []FreestandingIROperation {
	var result []FreestandingIROperation
	appendOperation := func(code string, expression ast.Expr, target, value string) {
		operation := FreestandingIROperation{Code: code, Target: target, Value: value}
		if expression != nil {
			operation.Type = freestandingIRTypeID(root, info.TypeOf(expression))
		}
		result = append(result, operation)
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.DeclStmt:
			appendOperation("declare", nil, "", "")
		case *ast.AssignStmt:
			var targets []string
			for _, target := range node.Lhs {
				targets = append(targets, freestandingIRTarget(info, target))
			}
			var expression ast.Expr
			if len(node.Rhs) != 0 {
				expression = node.Rhs[0]
			}
			appendOperation("assign:"+node.Tok.String(), expression, strings.Join(targets, ","), "")
		case *ast.ReturnStmt:
			var expression ast.Expr
			if len(node.Results) != 0 {
				expression = node.Results[0]
			}
			appendOperation("return", expression, "", "")
		case *ast.IfStmt:
			appendOperation("if", node.Cond, "", "")
		case *ast.ForStmt:
			appendOperation("for", node.Cond, "", "")
		case *ast.SwitchStmt:
			appendOperation("switch", node.Tag, "", "")
		case *ast.CaseClause:
			appendOperation("case", nil, "", fmt.Sprintf("%d", len(node.List)))
		case *ast.BranchStmt:
			appendOperation("branch:"+node.Tok.String(), nil, "", "")
		case *ast.IncDecStmt:
			appendOperation("update:"+node.Tok.String(), node.X, freestandingIRTarget(info, node.X), "")
		case *ast.BinaryExpr:
			appendOperation("binary:"+node.Op.String(), node, "", "")
		case *ast.UnaryExpr:
			appendOperation("unary:"+node.Op.String(), node, "", "")
		case *ast.CallExpr:
			code := "call"
			target := ""
			if identifier, ok := node.Fun.(*ast.Ident); ok {
				switch object := info.ObjectOf(identifier).(type) {
				case *types.TypeName:
					code = "convert"
					target = freestandingIRTypeID(root, object.Type())
				case *types.Func:
					target = callableName(object)
				case *types.Builtin:
					code = "builtin"
					target = object.Name()
				}
			}
			appendOperation(code, node, target, "")
		case *ast.IndexExpr:
			value := "dynamic"
			if constantValue := info.Types[node.Index].Value; constantValue != nil {
				value = constantValue.ExactString()
			}
			appendOperation("index", node, "", value)
		case *ast.SelectorExpr:
			appendOperation("select", node, node.Sel.Name, "")
		case *ast.CompositeLit:
			appendOperation("literal", node, "", fmt.Sprintf("%d", len(node.Elts)))
		case *ast.BasicLit:
			value := node.Value
			if typed := info.Types[node]; typed.Value != nil {
				value = typed.Value.ExactString()
			}
			appendOperation("constant", node, "", value)
		}
		return true
	})
	return result
}

func freestandingIRTarget(info *types.Info, expression ast.Expr) string {
	switch expression := expression.(type) {
	case *ast.Ident:
		if object := info.ObjectOf(expression); object != nil {
			return object.Name()
		}
		return expression.Name
	case *ast.SelectorExpr:
		return freestandingIRTarget(info, expression.X) + "." + expression.Sel.Name
	case *ast.IndexExpr:
		index := "dynamic"
		if value := info.Types[expression.Index].Value; value != nil {
			index = value.ExactString()
		}
		return freestandingIRTarget(info, expression.X) + "[" + index + "]"
	default:
		return fmt.Sprintf("%T", expression)
	}
}

func encodeFreestandingIR(module FreestandingIRModule) ([]byte, FreestandingIRSummary, error) {
	encoded, err := json.MarshalIndent(module, "", "  ")
	if err != nil {
		return nil, FreestandingIRSummary{}, err
	}
	encoded = append(encoded, '\n')
	sum := sha256.Sum256(encoded)
	operations := 0
	for _, function := range module.Functions {
		operations += len(function.Operations)
	}
	return encoded, FreestandingIRSummary{
		Version: module.Version, Digest: "sha256:" + hex.EncodeToString(sum[:]),
		TypeCount: len(module.Types), FunctionCount: len(module.Functions),
		OperationCount: operations, EntrySymbol: module.EntrySymbol,
	}, nil
}
