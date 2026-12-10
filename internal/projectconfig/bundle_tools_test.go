package projectconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundleToolDefaults(t *testing.T) {
	bundle := t.TempDir()
	driver := filepath.Join(bundle, "pomec")
	if err := os.WriteFile(driver, nil, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "pomec")
	if err := os.Symlink(driver, link); err != nil {
		t.Fatal(err)
	}
	var koichiro, cxx string
	path, err := fillToolDefaults(link, &koichiro, &cxx)
	if err != nil || path != "" || koichiro != "koichiro" || cxx != "clang++" {
		t.Fatalf("PATH defaults: settings=%q, Koichiro=%q, C++=%q, err=%v", path, koichiro, cxx, err)
	}
	settings := filepath.Join(bundle, BundleToolsFilename)
	if err := os.WriteFile(settings, []byte(`{"version":1,"tools":{"koichiro":"./tools with spaces/koichiro","cxx":"/opt/llvm/bin/clang++"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	path, err = fillToolDefaults(link, &koichiro, &cxx)
	if err != nil || path != settings || koichiro != filepath.Join(bundle, "tools with spaces", "koichiro") || cxx != "/opt/llvm/bin/clang++" {
		t.Fatalf("installed defaults: settings=%q, Koichiro=%q, C++=%q, err=%v", path, koichiro, cxx, err)
	}
	koichiro = "explicit-checker"
	_, err = fillToolDefaults(link, nil, &cxx)
	if err != nil || koichiro != "explicit-checker" {
		t.Fatalf("explicit selection changed: Koichiro=%q, err=%v", koichiro, err)
	}
	if err = os.WriteFile(settings, []byte(`{"version":1,"tools":{"koichiro":""}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = fillToolDefaults(link, &koichiro, nil); err == nil || !strings.Contains(err.Error(), BundleToolsFilename) {
		t.Fatalf("invalid settings did not identify the failed file: %v", err)
	}
}
