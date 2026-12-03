package buildcli

import (
	"go-to-nim/internal/kenbichecks"
	"go-to-nim/internal/projectconfig"
	"time"
)

func applyProject(o *Options, c projectconfig.Config, command string, selected map[string]bool) {
	n := &o.Native
	checks, _ := kenbichecks.Parse(c.KenbiChecks) // Project decoding validates the list.
	n.Source.KenbiChecks |= checks
	n.Source.CPPDefines = append(append([]string(nil), c.CPPDefines...), n.Source.CPPDefines...)
	setPath := func(flag string, destination *string, value *string) {
		if value != nil && !selected[flag] {
			*destination = c.FilePath(*value)
		}
	}
	if n.Source.SourceFile == "" && c.Entry != nil {
		n.Source.SourceFile = c.FilePath(*c.Entry)
	}
	if command == "build" && !n.Object {
		setPath("o", &n.Output, c.Output)
	}
	setPath("module-root", &n.Source.ModuleRoot, c.ModuleRoot)
	setPath("cpp-bindings", &n.Source.CPPBindings, c.CPPBindings)
	for _, item := range []struct {
		flag  string
		dest  *string
		value *string
	}{{"frontend", &n.Source.Frontend, c.Tools.Frontend}, {"kenbi", &n.Kenbi, c.Tools.Kenbi}, {"cxx", &n.CXX, c.Tools.CXX}} {
		if item.value != nil && !selected[item.flag] {
			*item.dest = c.ToolPath(*item.value)
		}
	}
	resolve := func(paths []string) []string {
		result := make([]string, len(paths))
		for i, path := range paths {
			result[i] = c.FilePath(path)
		}
		return result
	}
	n.IncludeDirs = append(resolve(c.IncludeDirs), n.IncludeDirs...)
	n.LibraryDirs = append(resolve(c.LibraryDirs), n.LibraryDirs...)
	n.Libraries = append(append([]string{}, c.Libraries...), n.Libraries...)
	if c.Optimization != nil && !selected["O"] {
		n.Optimize = *c.Optimization
	}
	if c.BoxSlots != nil && !selected["box-slots"] {
		n.Source.BoxSlots = c.BoxSlots
	}
	if c.BuildTimeout != nil && !selected["timeout"] {
		o.BuildTimeout, _ = time.ParseDuration(*c.BuildTimeout)
	}
	if (command == "run" || command == "test") && c.RunTimeout != nil && !selected["run-timeout"] {
		o.RunTimeout, _ = time.ParseDuration(*c.RunTimeout)
	}
	n.ProtectedInputs = append(n.ProtectedInputs, c.Path)
}
