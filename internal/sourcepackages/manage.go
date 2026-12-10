package sourcepackages

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

type Options struct {
	Project, Action, Entry, Registry string
	Arguments                        []string
}

type packageOperation struct {
	resolve, saveCaret bool
}

// Manage publishes the lock only after every selected snapshot is available.
func Manage(ctx context.Context, o Options, log io.Writer) error {
	project, err := filepath.Abs(o.Project)
	if err != nil {
		return err
	}
	directory := filepath.Dir(project)
	state, err := packageState(directory, true)
	if err != nil {
		return err
	}
	guard, err := acquire(ctx, filepath.Join(state, "guard"), true)
	if err != nil {
		return err
	}
	defer guard.Close()
	store := filepath.Join(state, "packages")
	if err = ensureDirectory(store, true); err != nil {
		return err
	}
	current, err := readLock(directory)
	if err != nil {
		return err
	}
	next := lockFile{Version: 1, Packages: maps.Clone(current.Packages)}
	requests, err := applyRequest(ctx, o, directory, next.Packages)
	if err != nil {
		return err
	}
	if len(requests) == 0 && reflect.DeepEqual(current.Packages, next.Packages) {
		_, err = fmt.Fprintln(log, "No source package changes")
		return err
	}
	resolver := newGraphResolver(ctx, store)
	previousSnapshots := snapshotTrees(current.Packages)
	kept := previousSnapshots
	defer func() {
		for digest := range resolver.created {
			if !kept[digest] {
				os.RemoveAll(filepath.Join(store, digest))
			}
		}
	}()
	for _, name := range slices.Sorted(maps.Keys(requests)) {
		request := requests[name]
		dep, err := resolver.resolve(directory, next.Packages[name], request.resolve, 1)
		if err != nil {
			return fmt.Errorf("source package %s: %w", name, err)
		}
		if request.saveCaret {
			precedence, _, _ := strings.Cut(dep.Version, "+")
			dep.Requirement = "^" + precedence
		}
		next.Packages[name] = dep
	}
	if !reflect.DeepEqual(current.Packages, next.Packages) {
		if err = validateLock(directory, next); err != nil {
			return err
		}
		if err = writeLock(ctx, project, next); err != nil {
			return err
		}
		kept = snapshotTrees(next.Packages)
	}
	for digest := range previousSnapshots {
		if kept[digest] {
			continue
		}
		if err = os.RemoveAll(filepath.Join(store, digest)); err != nil {
			return fmt.Errorf("dependency changes saved; could not remove unused source snapshot: %w", err)
		}
	}
	if o.Action == "uninstall" {
		for _, name := range o.Arguments {
			if _, err = fmt.Fprintln(log, "Removed", name); err != nil {
				return err
			}
		}
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(next.Packages)) {
		if _, err = fmt.Fprintf(log, "%s %s\n", name, next.Packages[name].Version); err != nil {
			return err
		}
	}
	if len(next.Packages) == 0 {
		_, err = fmt.Fprintln(log, "No source packages installed")
	}
	return err
}

func applyRequest(ctx context.Context, o Options, directory string, packages map[string]dependency) (map[string]packageOperation, error) {
	requests := make(map[string]packageOperation)
	switch o.Action {
	case "install":
		return installRequests(ctx, o, directory, packages)
	case "update", "uninstall":
		names := o.Arguments
		if len(names) == 0 && o.Action == "update" {
			names = slices.Sorted(maps.Keys(packages))
		}
		if len(names) == 0 && o.Action == "uninstall" {
			return nil, fmt.Errorf("uninstall requires at least one package name")
		}
		for _, name := range names {
			if _, exists := packages[name]; !exists {
				return nil, fmt.Errorf("source package is not installed: %s", name)
			}
			requests[name] = packageOperation{resolve: true}
		}
		if o.Action == "uninstall" {
			for name := range requests {
				delete(packages, name)
			}
			clear(requests)
		}
	default:
		return nil, fmt.Errorf("unknown source package operation %q", o.Action)
	}
	return requests, nil
}

func materialize(ctx context.Context, repository, store string, dep dependency, resolve bool) (dependency, bool, error) {
	var selected release
	if resolve {
		var err error
		selected, err = selectRelease(ctx, repository, dep.Requirement)
		if err != nil {
			return dep, false, err
		}
		if pinned, ok := parseVersion(dep.Version); ok && pinned.compare(selected.version) >= 0 {
			selected = release{}
		}
	}
	if selected.tag == "" {
		snapshot := filepath.Join(store, dep.Tree)
		if _, err := os.Lstat(snapshot); err == nil {
			if verifySnapshot(snapshot, dep) == nil {
				return dep, false, nil
			}
		} else if !os.IsNotExist(err) {
			return dep, false, err
		}
	} else {
		// A newer version has its own commit and snapshot checksum.
		dep.Version, dep.Commit, dep.Tree, dep.Manifest = "", "", "", ""
	}
	return fetchPackage(ctx, store, repository, dep, selected)
}
