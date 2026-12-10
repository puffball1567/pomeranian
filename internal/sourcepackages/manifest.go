package sourcepackages

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const manifestName = "pomec.package.json"

type packageRequest struct {
	Repository string `json:"repository"`
	Version    string `json:"version"`
	Entry      string `json:"entry,omitempty"`
}

type packageManifest struct {
	Version      int                       `json:"version"`
	Dependencies map[string]packageRequest `json:"dependencies"`
}

func childRepository(parent, repository string) (string, error) {
	if strings.HasPrefix(parent, "https://") && !strings.HasPrefix(repository, "https://") {
		return "", fmt.Errorf("a remote package dependency must use an HTTPS Git URL")
	}
	return repositoryPath(parent, repository)
}

func readPackageManifest(root string) (map[string]packageRequest, string, error) {
	path := filepath.Join(root, manifestName)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	if !info.Mode().IsRegular() || info.Size() > fileLimit {
		return nil, "", fmt.Errorf("invalid source package manifest file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	var manifest packageManifest
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&manifest); err != nil {
		return nil, "", fmt.Errorf("invalid source package manifest: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF || manifest.Version != 1 || len(manifest.Dependencies) > maxPackages {
		return nil, "", fmt.Errorf("invalid source package manifest structure")
	}
	for name, request := range manifest.Dependencies {
		if request.Entry == "" {
			request.Entry = "index.pome"
		}
		if !validName(name) || !sourcePath(request.Entry) {
			return nil, "", fmt.Errorf("invalid source manifest dependency %q", name)
		}
		if _, err = parseConstraint(request.Version); err != nil {
			return nil, "", fmt.Errorf("source manifest dependency %s: %w", name, err)
		}
		manifest.Dependencies[name] = request
	}
	digest := sha256.Sum256(data)
	return manifest.Dependencies, hex.EncodeToString(digest[:]), nil
}

func dependencyRequests(root string, dep dependency) (map[string]packageRequest, error) {
	requests, digest, err := readPackageManifest(root)
	if err != nil {
		return nil, err
	}
	if digest != dep.Manifest {
		return nil, fmt.Errorf("source package manifest differs from the package lock")
	}
	return requests, nil
}

func matchesRequest(dep dependency, request packageRequest) bool {
	return dep.Repository == request.Repository && dep.Requirement == request.Version && dep.Entry == request.Entry
}

func checkLockedRequests(requests map[string]packageRequest, locked map[string]dependency) error {
	if len(requests) != len(locked) {
		return fmt.Errorf("locked dependency list differs from the source package manifest")
	}
	for name, request := range requests {
		if !matchesRequest(locked[name], request) {
			return fmt.Errorf("locked dependency %q differs from the source package manifest", name)
		}
	}
	return nil
}
