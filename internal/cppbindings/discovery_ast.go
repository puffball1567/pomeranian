package cppbindings

import (
	"encoding/json"
	"fmt"
	"io"
)

const MaxDiscoveryASTBytes = 64 << 20
const discoveryProbe = "__hakuryu_binding_types"

type discoveryType struct {
	Qual      string `json:"qualType"`
	Desugared string `json:"desugaredQualType"`
}
type discoveryNode struct {
	Kind     string          `json:"kind"`
	Name     string          `json:"name"`
	Mangled  string          `json:"mangledName"`
	Storage  string          `json:"storageClass"`
	Language string          `json:"language"`
	Implicit bool            `json:"isImplicit"`
	Inline   bool            `json:"isInline"`
	Variadic bool            `json:"variadic"`
	Deleted  bool            `json:"explicitlyDeleted"`
	Complete bool            `json:"completeDefinition"`
	Tag      string          `json:"tagUsed"`
	Access   string          `json:"access"`
	Type     discoveryType   `json:"type"`
	EnumTag  string          `json:"scopedEnumTag"`
	EnumBase discoveryType   `json:"fixedUnderlyingType"`
	Inner    []discoveryNode `json:"inner"`
}
type discoveryAlias struct{ spelling, scope, access string }
type discoveryClass struct{ access string }
type discoveryFunction struct {
	node           discoveryNode
	scope, linkage string
	template       bool
	owner, access  string
}
type discoveryIndex struct {
	aliases                map[string]discoveryAlias
	functions              map[string][]discoveryFunction
	probes                 map[string]string
	enums                  map[string]discoveryEnum
	classes                map[string]discoveryClass
	namespaces             map[string]bool
	inlineChildren         map[string][]string
	verifyComputedNoexcept bool
}

func readDiscoveryAST(r io.Reader) (discoveryIndex, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxDiscoveryASTBytes+1))
	if err != nil {
		return discoveryIndex{}, err
	}
	if len(b) > MaxDiscoveryASTBytes {
		return discoveryIndex{}, fmt.Errorf("Clang AST exceeds 64 MiB")
	}
	var root discoveryNode
	if err = json.Unmarshal(b, &root); err != nil {
		return discoveryIndex{}, fmt.Errorf("Clang AST: %w", err)
	}
	if root.Kind != "TranslationUnitDecl" {
		return discoveryIndex{}, fmt.Errorf("Clang AST requires a translation unit")
	}
	x := discoveryIndex{aliases: map[string]discoveryAlias{}, functions: map[string][]discoveryFunction{}, probes: map[string]string{}, enums: map[string]discoveryEnum{}, classes: map[string]discoveryClass{}, namespaces: map[string]bool{}, inlineChildren: map[string][]string{}}
	nodes := 0
	var visit func(discoveryNode, string, string, int) error
	visit = func(n discoveryNode, scope, linkage string, depth int) error {
		nodes++
		if depth > 256 || nodes > 250000 {
			return fmt.Errorf("Clang declaration inventory exceeds limits")
		}
		switch n.Kind {
		case "NamespaceDecl":
			if n.Name == "" {
				return nil
			}
			parent := scope
			scope = discoveryQualified(parent, n.Name)
			if n.Inline && !x.namespaces[scope] {
				x.inlineChildren[parent] = append(x.inlineChildren[parent], scope)
			}
			x.namespaces[scope] = true
		case "LinkageSpecDecl":
			if n.Language == "C" {
				linkage = "c"
			} else {
				linkage = ""
			}
		case "TypedefDecl", "TypeAliasDecl":
			spelling := discoveryDeclaredType(n.Type)
			if scope == discoveryProbe && n.Type.Desugared != "" {
				spelling = n.Type.Desugared
			}
			x.aliases[discoveryQualified(scope, n.Name)] = discoveryAlias{spelling: spelling, scope: scope}
			if scope == discoveryProbe {
				if _, ok := x.probes[n.Name]; ok {
					return fmt.Errorf("duplicate discovery target probe")
				}
				x.probes[n.Name] = spelling
				if n.Type.Qual != spelling {
					x.aliases[n.Type.Qual] = discoveryAlias{spelling: spelling}
				}
			}
			return nil
		case "FunctionDecl", "FunctionTemplateDecl":
			if !n.Implicit {
				if n.Language == "C" {
					linkage = "c"
				}
				key := discoveryQualified(scope, n.Name)
				x.functions[key] = append(x.functions[key], discoveryFunction{node: n, scope: scope, linkage: linkage, template: n.Kind == "FunctionTemplateDecl"})
			}
			return nil
		case "CXXRecordDecl":
			if n.Complete && !n.Implicit && n.Name != "" && (n.Tag == "class" || n.Tag == "struct") {
				return x.indexClass(n, scope, "public", depth, &nodes)
			}
			return nil
		case "EnumDecl":
			return x.indexEnum(n, scope, "public", depth, &nodes)
		case "TranslationUnitDecl":
		default:
			return nil // Never expose class members, locals or anonymous scopes.
		}
		for _, child := range n.Inner {
			if err := visit(child, scope, linkage, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err = visit(root, "", "", 0); err != nil {
		return x, err
	}
	return x, nil
}
func discoveryQualified(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "::" + name
}

// Preserve lexical qualification when resolving enum/alias identities. Clang's
// desugared spelling can drop a leading :: and change lookup in a nested scope.
// Target scalar probes separately use their desugared builtin representation.
func discoveryDeclaredType(t discoveryType) string {
	if t.Qual != "" {
		return t.Qual
	}
	return t.Desugared
}
