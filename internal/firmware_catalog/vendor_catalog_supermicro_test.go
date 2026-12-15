package firmware_catalog

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// writeTestZip creates a zip archive at zipPath holding one entry per name,
// each with the given content.
func writeTestZip(t *testing.T, zipPath string, content string, names ...string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %q: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry %q: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
}

func TestExtractBinFileFromZip(t *testing.T) {
	binsDir := filepath.Join(t.TempDir(), "outer", "bins")
	if err := os.MkdirAll(binsDir, 0755); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(binsDir, "BIOS_X13.zip")
	writeTestZip(t, zipPath, "FIRMWARE", "readme.txt", "BIOS_X13.bin")

	vc := &VendorCatalog{VendorLocalBinariesPath: binsDir}
	name, err := vc.extractBinFileFromZip(zipPath, "BIOS_X13.zip")
	if err != nil {
		t.Fatalf("extractBinFileFromZip: %v", err)
	}
	if name != "BIOS_X13.bin" {
		t.Errorf("returned name = %q, want %q", name, "BIOS_X13.bin")
	}
	got, err := os.ReadFile(filepath.Join(binsDir, ".extracted", "BIOS_X13.bin"))
	if err != nil {
		t.Fatalf("extracted file missing: %v", err)
	}
	if string(got) != "FIRMWARE" {
		t.Errorf("extracted content = %q, want %q", got, "FIRMWARE")
	}

	// A second call uses the cached extraction.
	if name, err := vc.extractBinFileFromZip(zipPath, "BIOS_X13.zip"); err != nil || name != "BIOS_X13.bin" {
		t.Errorf("cached call: name=%q err=%v", name, err)
	}
}

// TestExtractBinFileFromZipRejectsEscapingEntries guards against zip-slip:
// an entry name that resolves outside <vendor-local-binaries-path>/.extracted
// must be refused, and nothing may be written outside that directory.
func TestExtractBinFileFromZipRejectsEscapingEntries(t *testing.T) {
	tests := []struct {
		name      string
		entryName string
		// escapedPath, relative to binsDir, is where an unconfined write would land.
		escapedPath string
	}{
		{"parent traversal", "../../something.bin", "../something.bin"},
		{"deep traversal", "../../../../../../../../something.bin", ""},
		{"traversal after a subdirectory", "sub/../../../something.bin", "../something.bin"},
		{"absolute path", "/something.bin", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			binsDir := filepath.Join(t.TempDir(), "outer", "bins")
			if err := os.MkdirAll(binsDir, 0755); err != nil {
				t.Fatal(err)
			}
			zipPath := filepath.Join(binsDir, "evil.zip")
			writeTestZip(t, zipPath, "PAYLOAD", tt.entryName)

			vc := &VendorCatalog{VendorLocalBinariesPath: binsDir}
			if name, err := vc.extractBinFileFromZip(zipPath, "evil.zip"); err == nil {
				t.Fatalf("expected an error for entry %q, got name %q", tt.entryName, name)
			}

			if tt.escapedPath != "" {
				if _, err := os.Stat(filepath.Join(binsDir, tt.escapedPath)); !os.IsNotExist(err) {
					t.Errorf("file written outside the extraction directory at %s (stat err=%v)", tt.escapedPath, err)
				}
			}
		})
	}
}

// TestExtractBinFileFromZipRefusesSymlinkOutOfExtractDir checks that a symlink
// planted inside .extracted cannot redirect the write outside it.
func TestExtractBinFileFromZipRefusesSymlinkOutOfExtractDir(t *testing.T) {
	base := t.TempDir()
	binsDir := filepath.Join(base, "bins")
	outsideDir := filepath.Join(base, "outside")
	extractDir := filepath.Join(binsDir, ".extracted")
	for _, d := range []string{extractDir, outsideDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outsideDir, filepath.Join(extractDir, "link")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	zipPath := filepath.Join(binsDir, "evil.zip")
	writeTestZip(t, zipPath, "PAYLOAD", "link/something.bin")

	vc := &VendorCatalog{VendorLocalBinariesPath: binsDir}
	if name, err := vc.extractBinFileFromZip(zipPath, "evil.zip"); err == nil {
		t.Fatalf("expected an error, got name %q", name)
	}
	if _, err := os.Stat(filepath.Join(outsideDir, "something.bin")); !os.IsNotExist(err) {
		t.Errorf("file written through the symlink outside the extraction directory (stat err=%v)", err)
	}
}
