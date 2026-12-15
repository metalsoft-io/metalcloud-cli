package os_template

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metalsoft-io/metalcloud-cli/pkg/utils"
)

func writeSizedZip(t *testing.T, sizes map[string]int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "archive.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, size := range sizes {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(strings.Repeat("A", size))); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractZipStopsAtTheSizeLimit(t *testing.T) {
	old := maxExtractBytes
	maxExtractBytes = 100
	t.Cleanup(func() { maxExtractBytes = old })

	// One entry under the limit extracts.
	if err := extractZip(writeSizedZip(t, map[string]int{"a.txt": 60}), t.TempDir()); err != nil {
		t.Fatalf("60 bytes under a 100 byte limit: %v", err)
	}

	// The limit is a total: two entries that fit alone but not together are refused.
	err := extractZip(writeSizedZip(t, map[string]int{"a.txt": 60, "b.txt": 60}), t.TempDir())
	if !errors.Is(err, utils.ErrTooLarge) {
		t.Errorf("120 bytes over a 100 byte limit: err=%v, want ErrTooLarge", err)
	}

	// A single entry over the limit is refused.
	err = extractZip(writeSizedZip(t, map[string]int{"big.txt": 1000}), t.TempDir())
	if !errors.Is(err, utils.ErrTooLarge) {
		t.Errorf("1000 bytes over a 100 byte limit: err=%v, want ErrTooLarge", err)
	}
}

func TestGetDirectoryTemplateAssets_RefusesSymlinkOutsideDirectory(t *testing.T) {
	dir := newTemplateDirectory(t)
	secret := filepath.Join(t.TempDir(), "id_rsa")
	if err := os.WriteFile(secret, []byte("PRIVATE KEY"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(dir, "Ubuntu", "24.04", "test", "stolen.txt")); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}

	assets, err := getDirectoryTemplateAssets(dir)
	if err == nil {
		t.Fatalf("symlink out of the directory was read: %v", assets)
	}
	if !strings.Contains(err.Error(), "stolen.txt") {
		t.Errorf("error does not name the file: %v", err)
	}
}

func TestGetDirectoryTemplateAssets_FollowsSymlinkInsideDirectory(t *testing.T) {
	dir := newTemplateDirectory(t)
	if err := os.Symlink("autoinstall.yaml", filepath.Join(dir, "Ubuntu", "24.04", "test", "copy.yaml")); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}

	assets, err := getDirectoryTemplateAssets(dir)
	if err != nil {
		t.Fatalf("symlink inside the directory: %v", err)
	}
	tmpl := assets["Ubuntu/24.04/test"]
	if tmpl.Assets["copy.yaml"].ContentBase64 == "" || tmpl.Assets["copy.yaml"] != tmpl.Assets["autoinstall.yaml"] {
		t.Errorf("copy.yaml = %+v, want the same content as autoinstall.yaml", tmpl.Assets["copy.yaml"])
	}
}
