package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const bundleThirdPartyNotices = `# Third-party notices

The Go-built pomec and pomeranian-bindings binaries incorporate Go runtime
and standard-library code. See the [Go license](licenses/go/LICENSE).
Additional notices from the Go standard-library dependencies selected for the
build are under licenses/go, using their paths from the Go toolchain.

Koichiro and Clang are supplied by the installation environment.
[Koichiro license](https://github.com/puffball1567/koichiro#license)
[Clang license](https://llvm.org/LICENSE.txt)

The C++ frontend uses the selected native toolchain's standard library.
The documented Linux profile uses GNU libstdc++.
[GNU libstdc++ license and runtime exception](https://gcc.gnu.org/onlinedocs/libstdc++/manual/license.html)

See [LICENSE](LICENSE), [NOTICE](NOTICE) and the
[generated-output permission](docs/generated-output-permission.md) for
Pomeranian's own terms.
`

func stageLicenses(root, stage string, goOutput func(...string) ([]byte, error)) error {
	for _, name := range []string{"LICENSE", "NOTICE", "docs/generated-output-permission.md"} {
		path := filepath.FromSlash(name)
		if err := copyNotice(root, stage, path); err != nil {
			return err
		}
	}
	goRootOutput, err := goOutput("env", "GOROOT")
	if err != nil {
		return fmt.Errorf("locate the selected Go toolchain: %w", err)
	}
	goRoot := strings.TrimSpace(string(goRootOutput))
	if !filepath.IsAbs(goRoot) {
		return fmt.Errorf("selected Go toolchain returned an invalid GOROOT")
	}
	goNotices := filepath.Join(stage, "licenses", "go")
	if err = copyNotice(goRoot, goNotices, "LICENSE"); err != nil {
		return err
	}
	if err = copyNotice(goRoot, goNotices, "PATENTS"); err != nil && !os.IsNotExist(err) {
		return err
	}
	packages, err := goOutput("list", "-buildvcs=false", "-deps", "-f", "{{if .Standard}}{{.Dir}}{{end}}",
		"./tools/pomec", "./tools/pomeranian-bindings")
	if err != nil {
		return fmt.Errorf("list Go dependencies for license notices: %w", err)
	}
	if err = stageGoDependencyNotices(goRoot, goNotices, string(packages)); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stage, "THIRD_PARTY_NOTICES.md"), []byte(bundleThirdPartyNotices), 0644)
}

func stageGoDependencyNotices(goRoot, out, packages string) error {
	source := filepath.Join(goRoot, "src")
	noticeNames := []string{"LICENSE", "LICENSE.txt", "NOTICE", "NOTICE.txt", "COPYING", "PATENTS"}
	visited := map[string]bool{}
	for _, directory := range strings.Split(strings.TrimSpace(packages), "\n") {
		directory = strings.TrimSuffix(directory, "\r")
		if directory == "" {
			continue
		}
		rel, err := filepath.Rel(source, directory)
		if err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("Go dependency directory %q is outside GOROOT/src", directory)
		}
		// Include package-level notices and those at the root of a vendored module.
		for path := filepath.Join("src", rel); path != "." && !visited[path]; path = filepath.Dir(path) {
			visited[path] = true
			for _, notice := range noticeNames {
				if err := copyNotice(goRoot, out, filepath.Join(path, notice)); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
		}
	}
	return nil
}

func copyNotice(root, out, path string) error {
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return fmt.Errorf("license or notice is empty: %s", filepath.Join(root, path))
	}
	dest := filepath.Join(out, path)
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0644)
}
