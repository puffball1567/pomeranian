package compiler

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type NativeStackEntry struct {
	Function               string   `json:"function"`
	NativeSymbol           string   `json:"nativeSymbol"`
	CompiledStackBytes     uint64   `json:"compiledStackBytes"`
	UnresolvedCallees      []string `json:"unresolvedCallees,omitempty"`
	CompiledCallGraphCycle bool     `json:"compiledCallGraphCycle,omitempty"`
}

type NativeStackEvidence struct {
	Format                     string             `json:"format"`
	CallGraphFiles             int                `json:"callGraphFiles"`
	ConfiguredMaxStackBytes    uint64             `json:"configuredMaxStackBytes"`
	MaxCompiledStackBytes      uint64             `json:"maxCompiledStackBytes"`
	WithinCompiledStackLimit   bool               `json:"withinCompiledStackLimit"`
	CompiledStackBoundEnforced bool               `json:"compiledStackBoundEnforced"`
	ExternalStackPolicyNeeded  bool               `json:"externalStackPolicyNeeded"`
	Entries                    []NativeStackEntry `json:"entries"`
}

type compiledStackNode struct {
	bytes   uint64
	defined bool
	dynamic bool
}

type compiledCallGraph struct {
	nodes map[string]compiledStackNode
	edges map[string][]string
	files int
}

var (
	callGraphNodePattern     = regexp.MustCompile(`node: \{ title: "([^"]+)" label: ".*?([0-9]+) bytes \((static|dynamic)\)"`)
	callGraphBareNodePattern = regexp.MustCompile(`node: \{ title: "([^"]+)"`)
	callGraphEdgePattern     = regexp.MustCompile(`edge: \{ sourcename: "([^"]+)" targetname: "([^"]+)"`)
)

func measureCompiledStack(nimcache string, bounds []FunctionWorkBound, abiBounds []ABIWorkBound, limit uint64) (NativeStackEvidence, error) {
	graph, err := readCompiledCallGraph(nimcache)
	if err != nil {
		return NativeStackEvidence{}, err
	}
	evidence := NativeStackEvidence{
		Format:                     "GCC -fcallgraph-info=su",
		CallGraphFiles:             graph.files,
		ConfiguredMaxStackBytes:    limit,
		WithinCompiledStackLimit:   true,
		CompiledStackBoundEnforced: true,
	}
	measure := func(function, symbol string) error {
		root := graph.findSymbol(symbol)
		if root == "" {
			return fmt.Errorf("compiled call graph has no node for %s (%s)", function, symbol)
		}
		bytes, unresolved, cycle, dynamic := graph.stackFrom(root)
		if dynamic {
			return fmt.Errorf("compiled call graph for %s contains a dynamic stack frame", function)
		}
		entry := NativeStackEntry{
			Function:               function,
			NativeSymbol:           symbol,
			CompiledStackBytes:     bytes,
			UnresolvedCallees:      unresolved,
			CompiledCallGraphCycle: cycle,
		}
		evidence.Entries = append(evidence.Entries, entry)
		if bytes > evidence.MaxCompiledStackBytes {
			evidence.MaxCompiledStackBytes = bytes
		}
		if len(unresolved) != 0 || cycle {
			evidence.ExternalStackPolicyNeeded = true
		}
		if cycle {
			evidence.CompiledStackBoundEnforced = false
		}
		return nil
	}
	for _, bound := range bounds {
		if err := measure(bound.Function, bound.NativeSymbol); err != nil {
			return NativeStackEvidence{}, err
		}
	}
	for _, bound := range abiBounds {
		if err := measure("C ABI "+bound.Symbol, bound.Symbol); err != nil {
			return NativeStackEvidence{}, err
		}
	}
	sort.Slice(evidence.Entries, func(i, j int) bool { return evidence.Entries[i].Function < evidence.Entries[j].Function })
	evidence.WithinCompiledStackLimit = evidence.MaxCompiledStackBytes <= limit
	return evidence, nil
}

func readCompiledCallGraph(root string) (*compiledCallGraph, error) {
	graph := &compiledCallGraph{nodes: make(map[string]compiledStackNode), edges: make(map[string][]string)}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".ci") {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		graph.files++
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 4096), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if match := callGraphNodePattern.FindStringSubmatch(line); match != nil {
				bytes, err := strconv.ParseUint(match[2], 10, 64)
				if err != nil {
					return err
				}
				graph.nodes[match[1]] = compiledStackNode{bytes: bytes, defined: true, dynamic: match[3] == "dynamic"}
				continue
			}
			if match := callGraphBareNodePattern.FindStringSubmatch(line); match != nil {
				if _, exists := graph.nodes[match[1]]; !exists {
					graph.nodes[match[1]] = compiledStackNode{}
				}
				continue
			}
			if match := callGraphEdgePattern.FindStringSubmatch(line); match != nil {
				graph.edges[match[1]] = append(graph.edges[match[1]], match[2])
			}
		}
		return scanner.Err()
	})
	if err != nil {
		return nil, err
	}
	if graph.files == 0 {
		return nil, fmt.Errorf("compiler produced no .ci stack call-graph files")
	}
	return graph, nil
}

func (g *compiledCallGraph) findSymbol(symbol string) string {
	for name, node := range g.nodes {
		if node.defined && (name == symbol || strings.HasPrefix(name, symbol+"__")) {
			return name
		}
	}
	return ""
}

func (g *compiledCallGraph) stackFrom(root string) (uint64, []string, bool, bool) {
	state := make(map[string]uint8)
	memo := make(map[string]uint64)
	unresolvedSet := make(map[string]bool)
	cycle := false
	dynamic := false
	var visit func(string) uint64
	visit = func(name string) uint64 {
		if state[name] == 2 {
			return memo[name]
		}
		if state[name] == 1 {
			cycle = true
			return 0
		}
		node := g.nodes[name]
		if !node.defined {
			unresolvedSet[portableStackSymbol(name)] = true
			return 0
		}
		if node.dynamic {
			dynamic = true
		}
		state[name] = 1
		var childMaximum uint64
		for _, child := range g.edges[name] {
			if value := visit(child); value > childMaximum {
				childMaximum = value
			}
		}
		state[name] = 2
		memo[name] = boundedAdd(node.bytes, childMaximum)
		return memo[name]
	}
	bytes := visit(root)
	unresolved := make([]string, 0, len(unresolvedSet))
	for name := range unresolvedSet {
		unresolved = append(unresolved, name)
	}
	sort.Strings(unresolved)
	return bytes, unresolved, cycle, dynamic
}

func portableStackSymbol(name string) string {
	if index := strings.LastIndexByte(name, ':'); index >= 0 {
		return name[index+1:]
	}
	return name
}
