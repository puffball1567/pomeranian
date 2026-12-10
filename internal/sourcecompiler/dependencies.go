package sourcecompiler

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"unicode/utf8"
)

// DependencyReport describes the source graph and the selected native catalog.
// Header names are catalog entries, before C++ include resolution.
type DependencyReport struct {
	Version         int      `json:"version"`
	Sources         []string `json:"sources"`
	StandardModules []string `json:"standardModules"`
	CPPBindings     string   `json:"cppBindings,omitempty"`
	NativeHeaders   []string `json:"nativeHeaders"`
}

func Dependencies(ctx context.Context, o Options) (DependencyReport, error) {
	report := DependencyReport{Version: 1, Sources: []string{}, StandardModules: []string{}, NativeHeaders: []string{}}
	if o.SourceFile == "" || o.Frontend == "" {
		return report, fmt.Errorf("dependency listing requires an entry source and a checked frontend")
	}
	catalog, err := loadBindings(ctx, o)
	if err != nil {
		return report, err
	}
	if o.CPPBindings != "" {
		report.CPPBindings, err = filepath.Abs(o.CPPBindings)
		if err != nil {
			return report, err
		}
	}
	if catalog != nil {
		report.NativeHeaders = append(report.NativeHeaders, catalog.Headers()...)
	}
	data, err := runFrontend(ctx, o, nil, catalog, []string{"--dependencies"})
	if err != nil {
		return report, err
	}
	for len(data) != 0 {
		index := bytes.IndexByte(data, 0)
		if index < 2 || !utf8.Valid(data[:index]) {
			return report, fmt.Errorf("invalid frontend dependency record")
		}
		path := string(data[1:index])
		switch data[0] {
		case 'f':
			if !filepath.IsAbs(path) {
				return report, fmt.Errorf("frontend reported a nonabsolute source path")
			}
			report.Sources = append(report.Sources, path)
		case 's':
			report.StandardModules = append(report.StandardModules, path)
		default:
			return report, fmt.Errorf("unknown frontend dependency kind")
		}
		data = data[index+1:]
	}
	if len(report.Sources) == 0 {
		return report, fmt.Errorf("frontend did not report an entry source")
	}
	sort.Strings(report.Sources)
	report.Sources = slices.Compact(report.Sources)
	sort.Strings(report.StandardModules)
	return report, ctx.Err()
}
