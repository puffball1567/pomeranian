package sourcepackages

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type release struct {
	tag, object string
	version     version
}

func gitCommand(ctx context.Context, args ...string) *exec.Cmd {
	options := []string{"-c", "protocol.allow=never", "-c", "protocol.https.allow=always",
		"-c", "protocol.file.allow=always", "-c", "core.hooksPath=/dev/null"}
	cmd := exec.CommandContext(ctx, "git", append(options, args...)...)
	for _, environment := range os.Environ() {
		key, _, _ := strings.Cut(environment, "=")
		switch key {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE", "GIT_PREFIX", "GIT_QUARANTINE_PATH",
			"GIT_TERMINAL_PROMPT":
			// Package fetches must use the temporary repository even when
			// the CLI was started from a Git hook.
			continue
		}
		cmd.Env = append(cmd.Env, environment)
	}
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0")
	return cmd
}

func gitOutput(ctx context.Context, args ...string) (string, error) {
	cmd := gitCommand(ctx, args...)
	data, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if failure, ok := err.(*exec.ExitError); ok && len(failure.Stderr) != 0 {
			return "", fmt.Errorf("Git: %s", strings.TrimSpace(string(failure.Stderr)))
		}
		return "", fmt.Errorf("Git: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func selectRelease(ctx context.Context, repository, requirement string) (release, error) {
	requested, err := parseConstraint(requirement)
	if err != nil {
		return release{}, err
	}
	tags, err := gitOutput(ctx, "ls-remote", "--tags", "--refs", "--", repository)
	if err != nil {
		return release{}, err
	}
	var best release
	for _, line := range strings.Split(tags, "\n") {
		object, ref, ok := strings.Cut(line, "\t")
		tag, tagged := strings.CutPrefix(ref, "refs/tags/")
		selected, valid := parseVersion(tag)
		if !ok || !tagged || !valid || !commitID.MatchString(object) || !requested.allows(selected) {
			continue
		}
		candidate := release{tag: tag, object: object, version: selected}
		if candidate.preferredTo(best) {
			best = candidate
		}
	}
	if best.tag == "" {
		return best, fmt.Errorf("no Git release matches %q", requirement)
	}
	return best, nil
}

func (r release) preferredTo(other release) bool {
	if other.tag == "" {
		return true
	}
	if order := r.version.compare(other.version); order != 0 {
		return order > 0
	}
	// Preserve the plain tag when several builds have equal precedence.
	if (r.version.build == "") != (other.version.build == "") {
		return r.version.build == ""
	}
	return r.tag > other.tag
}

func fetchPackage(ctx context.Context, store, repository string, dep dependency, selected release) (dependency, bool, error) {
	temp, err := os.MkdirTemp(store, ".fetch-")
	if err != nil {
		return dep, false, err
	}
	defer os.RemoveAll(temp)
	bare := filepath.Join(temp, "git")
	if _, err = gitOutput(ctx, "init", "--bare", "--quiet", bare); err != nil {
		return dep, false, err
	}
	ref := dep.Commit
	if selected.tag != "" {
		ref = "refs/tags/" + selected.tag
	}
	if _, err = gitOutput(ctx, "-C", bare, "fetch", "--quiet", "--depth=1", "--no-tags", "--", repository, ref); err != nil {
		return dep, false, err
	}
	if selected.tag != "" {
		object, err := gitOutput(ctx, "-C", bare, "rev-parse", "FETCH_HEAD")
		if err != nil {
			return dep, false, err
		}
		if object != selected.object {
			return dep, false, fmt.Errorf("source package tag moved during fetch: %s", selected.tag)
		}
	}
	commit, err := gitOutput(ctx, "-C", bare, "rev-parse", "FETCH_HEAD^{commit}")
	if err != nil {
		return dep, false, err
	}
	if !commitID.MatchString(commit) || (selected.tag == "" && dep.Commit != commit) {
		return dep, false, fmt.Errorf("Git did not return the selected commit")
	}
	snapshot := filepath.Join(temp, "source")
	if err = os.Mkdir(snapshot, 0755); err != nil {
		return dep, false, err
	}
	if err = unpackGit(ctx, bare, commit, snapshot, selected.tag != "" || dep.Manifest != ""); err != nil {
		return dep, false, err
	}
	_, manifest, err := readPackageManifest(snapshot)
	if err != nil {
		return dep, false, err
	}
	if selected.tag == "" && dep.Manifest != manifest {
		return dep, false, fmt.Errorf("source package manifest differs from the package lock")
	}
	dep.Manifest = manifest
	digest, err := snapshotDigest(snapshot, dep.Entry)
	if err != nil {
		return dep, false, err
	}
	if dep.Tree != "" && dep.Tree != digest {
		return dep, false, fmt.Errorf("source package contents differ from the package lock")
	}
	dep.Tree, dep.Commit = digest, commit
	if selected.tag != "" {
		dep.Version = strings.TrimPrefix(selected.tag, "v")
	}
	destination := filepath.Join(store, digest)
	if _, err = os.Lstat(destination); err == nil {
		if verifySnapshot(destination, dep) == nil {
			return dep, false, nil
		}
		// Only replace the managed cache once the restored snapshot is verified.
		retired := filepath.Join(temp, "damaged")
		if err = os.Rename(destination, retired); err != nil {
			return dep, false, err
		}
		if err = os.Rename(snapshot, destination); err != nil {
			return dep, false, errors.Join(err, os.Rename(retired, destination))
		}
		return dep, false, nil
	} else if !os.IsNotExist(err) {
		return dep, false, err
	}
	if err = os.Rename(snapshot, destination); err != nil {
		return dep, false, err
	}
	return dep, true, nil
}
