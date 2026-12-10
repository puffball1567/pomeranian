// Package koichirochecks describes additional analysis required for generated C++.
package koichirochecks

import (
	"fmt"
	"slices"
)

type Set uint8

const (
	Locks Set = 1 << iota
	TaggedUnions
	References
	Bounds
	Initialisation
)

// Mandatory holds the always-on axes that can also be requested explicitly.
const Mandatory = Bounds | Initialisation

type Axis struct {
	Flag       Set
	Name       string
	Annotation string
}

var axes = [...]Axis{
	{Bounds, "bounds", "@spatial"},
	{Initialisation, "initialisation", "@initcheck"},
	{Locks, "locks", "@threadsafe"},
	{TaggedUnions, "taggedUnions", "@typecheck"},
	{References, "references", "@refcheck"},
}

func Parse(names []string) (Set, error) {
	var result Set
	for _, name := range names {
		index := slices.IndexFunc(axes[:], func(axis Axis) bool { return axis.Name == name })
		if index < 0 {
			return 0, fmt.Errorf("unknown Koichiro check %q", name)
		}
		flag := axes[index].Flag
		if result&flag != 0 {
			return 0, fmt.Errorf("duplicate Koichiro check %q", name)
		}
		result |= flag
	}
	return result, nil
}

func (checks Set) Axes() []Axis {
	var active []Axis
	for _, axis := range axes {
		if checks&axis.Flag != 0 {
			active = append(active, axis)
		}
	}
	return active
}

func (checks Set) Names() []string {
	var names []string
	for _, axis := range checks.Axes() {
		names = append(names, axis.Name)
	}
	return names
}

// Annotate appends explicit file-wide markers.
func (checks Set) Annotate(cpp []byte) []byte {
	for _, axis := range checks.Axes() {
		cpp = append(cpp, "\n// "...)
		cpp = append(cpp, axis.Annotation...)
		cpp = append(cpp, " file\n"...)
	}
	return cpp
}
