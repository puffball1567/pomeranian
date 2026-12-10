package sourcepackages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const registryLimit = 1 << 20

type registryPackage struct {
	Repository  string   `json:"repository"`
	Entry       string   `json:"entry,omitempty"`
	Description string   `json:"description,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
}

type sourceRegistry struct {
	packages map[string]registryPackage
	base     string
}

func readSourceRegistry(ctx context.Context, directory, location string) (*sourceRegistry, error) {
	if location == "" {
		return nil, fmt.Errorf("set sourceRegistry in the project file or install with NAME REPOSITORY VERSION")
	}
	if strings.Contains(location, "://") {
		client := &http.Client{CheckRedirect: checkRegistryRedirect}
		return readRemoteRegistry(ctx, client, location)
	}
	if !filepath.IsAbs(location) {
		location = filepath.Join(directory, location)
	}
	info, err := os.Lstat(location)
	if err != nil {
		return nil, fmt.Errorf("read source registry: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > registryLimit {
		return nil, fmt.Errorf("source registry must be a regular file of at most 1 MiB")
	}
	file, err := os.Open(location)
	if err != nil {
		return nil, fmt.Errorf("read source registry: %w", err)
	}
	defer file.Close()
	return decodeRegistry(file, filepath.Dir(location))
}

func registryURL(u *url.URL) bool {
	return u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

func checkRegistryRedirect(request *http.Request, previous []*http.Request) error {
	if len(previous) >= 5 || !registryURL(request.URL) {
		return fmt.Errorf("unsafe or excessive source registry redirect")
	}
	return nil
}

func readRemoteRegistry(ctx context.Context, client *http.Client, location string) (*sourceRegistry, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil || !registryURL(request.URL) {
		return nil, fmt.Errorf("source registry must be an HTTPS URL without credentials, query or fragment")
	}
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch source registry: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("source registry returned HTTP %d", response.StatusCode)
	}
	return decodeRegistry(response.Body, location)
}

func decodeRegistry(input io.Reader, base string) (*sourceRegistry, error) {
	data, err := io.ReadAll(io.LimitReader(input, registryLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read source registry: %w", err)
	}
	if len(data) > registryLimit {
		return nil, fmt.Errorf("source registry exceeds 1 MiB")
	}
	registry, err := parseRegistry(data)
	if err != nil {
		return nil, fmt.Errorf("invalid source registry: %w", err)
	}
	registry.base = base
	return registry, nil
}

func parseRegistry(data []byte) (*sourceRegistry, error) {
	fields, err := registryObject(data)
	if err != nil {
		return nil, err
	}
	var version int
	if len(fields) != 2 || json.Unmarshal(fields["version"], &version) != nil || version != 1 {
		return nil, fmt.Errorf("expected version 1 and a packages object")
	}
	entries, err := registryObject(fields["packages"])
	if err != nil {
		return nil, fmt.Errorf("packages: %w", err)
	}
	registry := &sourceRegistry{packages: make(map[string]registryPackage, len(entries))}
	for name, encoded := range entries {
		if !validName(name) {
			return nil, fmt.Errorf("invalid package name %q", name)
		}
		fields, err := registryObject(encoded)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		var pkg registryPackage
		if json.Unmarshal(fields["repository"], &pkg.Repository) != nil || pkg.Repository == "" {
			return nil, fmt.Errorf("%s requires a repository", name)
		}
		if entry, supplied := fields["entry"]; supplied {
			if json.Unmarshal(entry, &pkg.Entry) != nil || !sourcePath(pkg.Entry) {
				return nil, fmt.Errorf("%s has an invalid source entry", name)
			}
			delete(fields, "entry")
		}
		if description, supplied := fields["description"]; supplied {
			var value *string
			if json.Unmarshal(description, &value) != nil || value == nil {
				return nil, fmt.Errorf("%s has an invalid description", name)
			}
			pkg.Description = *value
			delete(fields, "description")
		}
		if keywords, supplied := fields["keywords"]; supplied {
			if json.Unmarshal(keywords, &pkg.Keywords) != nil || pkg.Keywords == nil {
				return nil, fmt.Errorf("%s has invalid keywords", name)
			}
			for _, keyword := range pkg.Keywords {
				if strings.TrimSpace(keyword) == "" {
					return nil, fmt.Errorf("%s has an empty keyword", name)
				}
			}
			delete(fields, "keywords")
		}
		if len(fields) != 1 {
			return nil, fmt.Errorf("%s has an unknown registry field", name)
		}
		registry.packages[name] = pkg
	}
	return registry, nil
}

func registryObject(data []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	fields := map[string]json.RawMessage{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		name, ok := token.(string)
		if !ok || fields[name] != nil {
			return nil, fmt.Errorf("duplicate or invalid key %q", name)
		}
		var value json.RawMessage
		if err = decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[name] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("expected one JSON object")
	}
	return fields, nil
}

func (r *sourceRegistry) lookup(projectDir, name string) (repository, entry string, err error) {
	pkg, exists := r.packages[name]
	if !exists {
		return "", "", fmt.Errorf("source package %q is not in the configured registry", name)
	}
	repository, err = childRepository(r.base, pkg.Repository)
	if err != nil {
		return "", "", fmt.Errorf("source registry entry %s: %w", name, err)
	}
	if !strings.Contains(pkg.Repository, "://") && !filepath.IsAbs(pkg.Repository) {
		repository, err = filepath.Rel(projectDir, repository)
		if err != nil {
			return "", "", err
		}
		if !strings.HasPrefix(repository, "../") {
			repository = "./" + repository
		}
	}
	entry = pkg.Entry
	if entry == "" {
		entry = "index.pome"
	}
	return repository, entry, nil
}
