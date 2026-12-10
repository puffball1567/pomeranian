package sourcepackagecli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type vcpkgFile struct {
	path   string
	data   []byte
	mode   fs.FileMode
	exists bool
}

func readVcpkgFile(path string) (vcpkgFile, error) {
	snapshot := vcpkgFile{path: path, mode: 0644}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return snapshot, nil
	}
	if err != nil {
		return snapshot, err
	}
	if !info.Mode().IsRegular() {
		return snapshot, fmt.Errorf("vcpkg configuration must be a regular file: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return snapshot, err
	}
	defer file.Close()
	const maxSize = 1 << 20
	snapshot.data, err = io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return snapshot, err
	}
	if len(snapshot.data) > maxSize {
		return snapshot, fmt.Errorf("vcpkg configuration exceeds 1 MiB: %s", path)
	}
	snapshot.mode, snapshot.exists = info.Mode().Perm(), true
	return snapshot, nil
}

func (file vcpkgFile) write(data []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(file.path), ".pomec-vcpkg-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(data)
	if err := errors.Join(writeErr, temporary.Chmod(file.mode), temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), file.path)
}

func editVcpkgFiles(original []vcpkgFile, operation func() error) error {
	err := operation()
	if err == nil {
		return nil
	}
	for _, file := range original {
		if restoreErr := file.restore(); restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("restore %s: %w", file.path, restoreErr))
		}
	}
	return err
}

func (file vcpkgFile) restore() error {
	current, err := readVcpkgFile(file.path)
	if err != nil {
		return err
	}
	if !file.exists {
		if current.exists {
			return os.Remove(file.path)
		}
		return nil
	}
	if current.exists && current.mode == file.mode && bytes.Equal(current.data, file.data) {
		return nil
	}
	return file.write(file.data)
}

func vcpkgObject(file vcpkgFile) (map[string]json.RawMessage, error) {
	if !file.exists {
		return make(map[string]json.RawMessage), nil
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(file.data, &object); err != nil || object == nil {
		return nil, fmt.Errorf("invalid vcpkg JSON object: %s", file.path)
	}
	return object, nil
}

func addVcpkgPorts(manifest, configuration vcpkgFile, ports []string, run func(...string) error) error {
	fields, err := vcpkgObject(manifest)
	if err != nil {
		return err
	}
	config, err := vcpkgObject(configuration)
	if err != nil {
		return err
	}
	if data, exists := fields["vcpkg-configuration"]; exists && !configuration.exists {
		if err := json.Unmarshal(data, &config); err != nil || config == nil {
			return fmt.Errorf("invalid inline vcpkg configuration: %s", manifest.path)
		}
	}
	if !manifest.exists {
		if err := manifest.write([]byte("{}\n")); err != nil {
			return err
		}
	}
	directory := filepath.Dir(manifest.path)
	if fields["builtin-baseline"] == nil && config["default-registry"] == nil && config["registries"] == nil {
		if err := run("x-update-baseline", "--add-initial-baseline", "--x-manifest-root="+directory); err != nil {
			return err
		}
	}
	return run(append([]string{"add", "port"}, ports...)...)
}

func removeVcpkgPorts(manifest vcpkgFile, ports []string) error {
	fields, err := vcpkgObject(manifest)
	if err != nil {
		return err
	}
	var dependencies []json.RawMessage
	if value := fields["dependencies"]; value != nil {
		if err := json.Unmarshal(value, &dependencies); err != nil || dependencies == nil {
			return fmt.Errorf("invalid vcpkg dependencies array: %s", manifest.path)
		}
	}
	remove := make(map[string]bool, len(ports))
	for _, name := range ports {
		remove[name] = false
	}
	kept := make([]json.RawMessage, 0, len(dependencies))
	for _, dependency := range dependencies {
		var name string
		if err := json.Unmarshal(dependency, &name); err != nil {
			var object struct{ Name string }
			if err := json.Unmarshal(dependency, &object); err == nil {
				name = object.Name
			}
		}
		if name == "" {
			return fmt.Errorf("invalid dependency in %s", manifest.path)
		}
		if _, selected := remove[name]; selected {
			remove[name] = true
			continue
		}
		kept = append(kept, dependency)
	}
	for _, name := range ports {
		if !remove[name] {
			return fmt.Errorf("vcpkg port %q is not a direct dependency", name)
		}
	}
	fields["dependencies"], err = json.Marshal(kept)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	return manifest.write(append(data, '\n'))
}
