package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// countASTStatementCoverage uses Go's cover profile only as execution-range
// evidence. The denominator is parsed ast.Stmt nodes, excluding structural
// blocks, clauses, and empty statements. CaseClause and CommClause are AST
// structural nodes that satisfy ast.Stmt, but Go's cover profile does not emit
// an independently executable range for the clause itself. This avoids both
// those false misses and toolchain-dependent NumStmt weights while retaining
// source-positioned execution evidence.
func countASTStatementCoverage(root string, blocks map[string]profileBlock) (coverageCount, error) {
	byFile := make(map[string][]profileBlock)
	for _, block := range blocks {
		byFile[block.File] = append(byFile[block.File], block)
	}
	files := make([]string, 0, len(byFile))
	for name := range byFile {
		if !strings.HasSuffix(name, "_test.go") {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	var result coverageCount
	for _, name := range files {
		path, err := resolveProfileFile(root, name)
		if err != nil {
			return coverageCount{}, err
		}
		fileset := token.NewFileSet()
		file, err := parser.ParseFile(fileset, path, nil, 0)
		if err != nil {
			return coverageCount{}, fmt.Errorf("parse covered source %s: %w", name, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			statement, ok := node.(ast.Stmt)
			if !ok {
				return true
			}
			switch statement.(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.EmptyStmt:
				return true
			}
			result.Total++
			position := fileset.Position(statement.Pos())
			for _, block := range byFile[name] {
				if block.Covered && block.contains(position.Line, position.Column) {
					result.Covered++
					break
				}
			}
			return true
		})
	}
	if result.Total != 0 {
		result.Percent = float64(result.Covered) * 100 / float64(result.Total)
	}
	return result, nil
}

func resolveProfileFile(root, name string) (string, error) {
	candidates := []string{
		filepath.Join(root, filepath.FromSlash(name)),
		filepath.Join(filepath.Dir(root), filepath.FromSlash(name)),
	}
	prefix := filepath.Base(root) + "/"
	if strings.HasPrefix(name, prefix) {
		candidates = append(candidates, filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(name, prefix))))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("coverage profile source %q is outside the project root", name)
}

func (block profileBlock) contains(line, column int) bool {
	afterStart := line > block.StartLine || line == block.StartLine && column >= block.StartColumn
	beforeEnd := line < block.EndLine || line == block.EndLine && column < block.EndColumn
	return afterStart && beforeEnd
}
