package buildcli

import (
	"flag"
	"fmt"
	"strings"
)

type paths []string

func (p *paths) String() string { return strings.Join(*p, ", ") }
func (p *paths) Set(value string) error {
	*p = append(*p, value)
	return nil
}

// Compiler-style argument ordering allows options before or after the single
// source filename. A double dash protects filenames beginning with a dash.
func parse(f *flag.FlagSet, args []string) (string, error) {
	source, _, err := parseArguments(f, args, false)
	if err == nil && source == "" {
		return "", fmt.Errorf("accepts one source filename")
	}
	return source, err
}

func parseArguments(f *flag.FlagSet, args []string, run bool) (string, []string, error) {
	sources, program, err := parseList(f, args, run)
	if err != nil {
		return "", nil, err
	}
	if len(sources) > 1 {
		return "", nil, fmt.Errorf("accepts one source filename")
	}
	if len(sources) == 0 {
		return "", program, nil
	}
	return sources[0], program, nil
}

func parseList(f *flag.FlagSet, args []string, run bool) ([]string, []string, error) {
	var options, sources []string
	var program []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if run {
				program = append(program, args[i+1:]...)
			} else {
				sources = append(sources, args[i+1:]...)
			}
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			sources = append(sources, arg)
			continue
		}
		options = append(options, arg)
		name, _, assigned := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		entry := f.Lookup(name)
		if entry == nil {
			// Let flag produce its normal help or unknown-option diagnostic.
			if err := f.Parse(options); err != nil {
				return nil, nil, err
			}
			return nil, nil, fmt.Errorf("unknown option %s", arg)
		}
		if !assigned {
			if boolean, ok := entry.Value.(interface{ IsBoolFlag() bool }); ok && boolean.IsBoolFlag() {
				continue
			}
			if i+1 == len(args) {
				return nil, nil, fmt.Errorf("option %s requires a value", arg)
			}
			i++
			options = append(options, args[i])
		}
	}
	if err := f.Parse(options); err != nil {
		return nil, nil, err
	}
	for _, source := range sources {
		if source == "-" || source == "" {
			return nil, nil, fmt.Errorf("a source filename is required")
		}
	}
	return sources, program, nil
}
