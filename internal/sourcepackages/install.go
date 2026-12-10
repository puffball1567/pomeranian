package sourcepackages

import (
	"context"
	"fmt"
	"strings"
)

func installRequests(ctx context.Context, o Options, directory string, packages map[string]dependency) (map[string]packageOperation, error) {
	requests := make(map[string]packageOperation)
	if len(o.Arguments) == 0 {
		for name := range packages {
			requests[name] = packageOperation{}
		}
		return requests, nil
	}

	if len(o.Arguments) > 1 && strings.ContainsAny(o.Arguments[1], "/:\\") {
		if len(o.Arguments) != 3 {
			return nil, fmt.Errorf("direct Git installs require NAME REPOSITORY VERSION")
		}
		name, repository, requirement := o.Arguments[0], o.Arguments[1], o.Arguments[2]
		entry := o.Entry
		if entry == "" {
			entry = "index.pome"
		}
		err := queueInstall(directory, packages, requests, name, repository, requirement, entry, false)
		return requests, err
	}

	var registry *sourceRegistry
	for _, specifier := range o.Arguments {
		name, requirement, explicit := strings.Cut(specifier, "@")
		if !validName(name) {
			return nil, fmt.Errorf("invalid source package name %q", name)
		}
		if explicit {
			if _, err := parseConstraint(requirement); err != nil {
				return nil, fmt.Errorf("source package %s: %w", name, err)
			}
		}

		old, exists := packages[name]
		repository, entry := old.Repository, old.Entry
		if !exists {
			if registry == nil {
				var err error
				registry, err = readSourceRegistry(ctx, directory, o.Registry)
				if err != nil {
					return nil, fmt.Errorf("source package %s: %w", name, err)
				}
			}
			var err error
			repository, entry, err = registry.lookup(directory, name)
			if err != nil {
				return nil, err
			}
		}
		if o.Entry != "" {
			entry = o.Entry
		}
		if !explicit {
			requirement = old.Requirement
			if !exists {
				requirement = "*"
			}
		}
		if err := queueInstall(directory, packages, requests, name, repository, requirement, entry, !exists && !explicit); err != nil {
			return nil, err
		}
	}
	return requests, nil
}

func queueInstall(directory string, packages map[string]dependency, requests map[string]packageOperation,
	name, repository, requirement, entry string, saveCaret bool) error {
	if !validName(name) || !sourcePath(entry) {
		return fmt.Errorf("invalid package name or source entry")
	}
	if _, duplicate := requests[name]; duplicate {
		return fmt.Errorf("source package %s was requested more than once", name)
	}
	if _, err := repositoryPath(directory, repository); err != nil {
		return err
	}
	if _, err := parseConstraint(requirement); err != nil {
		return err
	}
	old, exists := packages[name]
	if !exists && len(packages) == maxPackages {
		return fmt.Errorf("project exceeds %d direct source packages", maxPackages)
	}
	same := exists && old.Repository == repository && old.Requirement == requirement && old.Entry == entry
	if !same {
		packages[name] = dependency{Repository: repository, Requirement: requirement, Entry: entry}
	}
	requests[name] = packageOperation{resolve: !same, saveCaret: saveCaret}
	return nil
}
