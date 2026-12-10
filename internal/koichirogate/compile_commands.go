package koichirogate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// compileCommandAlias preserves the compile flags for the unvouched copy of a
// translation unit. Koichiro looks up commands by the exact source path.
func compileCommandAlias(database, original, alias string) (string, error) {
	data, err := os.ReadFile(database)
	if err != nil {
		return "", err
	}
	var entries []map[string]json.RawMessage
	if err = json.Unmarshal(data, &entries); err != nil {
		return "", err
	}
	for _, entry := range entries {
		var file, directory string
		if json.Unmarshal(entry["file"], &file) != nil || json.Unmarshal(entry["directory"], &directory) != nil {
			continue
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(directory, file)
		}
		if filepath.Clean(file) != original {
			continue
		}
		// Koichiro drops the original source argument from command and arguments.
		entry["file"], _ = json.Marshal(alias)
		replacement, err := os.CreateTemp(filepath.Dir(database), ".koichiro-compile-commands-*.json")
		if err != nil {
			return "", err
		}
		err = json.NewEncoder(replacement).Encode([]map[string]json.RawMessage{entry})
		closeErr := replacement.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(replacement.Name())
			return "", err
		}
		return replacement.Name(), nil
	}
	return "", fmt.Errorf("compile database has no entry for %s", original)
}
