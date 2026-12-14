package firmware_catalog

import (
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/metalsoft-io/metalcloud-cli/pkg/utils"
)

func TestExtractBinFileFromZipRefusesOversizedBin(t *testing.T) {
	old := maxSupermicroBinBytes
	maxSupermicroBinBytes = 4
	t.Cleanup(func() { maxSupermicroBinBytes = old })

	binsDir := t.TempDir()
	zipPath := filepath.Join(binsDir, "BIOS_X13.zip")
	writeTestZip(t, zipPath, "FIRMWARE", "BIOS_X13.bin") // 8 bytes, over the 4 byte limit

	vc := &VendorCatalog{VendorLocalBinariesPath: binsDir}
	if name, err := vc.extractBinFileFromZip(zipPath, "BIOS_X13.zip"); err == nil {
		t.Fatalf("oversized .bin extracted as %q", name)
	}
	if _, err := os.Stat(filepath.Join(binsDir, ".extracted", "BIOS_X13.bin")); !os.IsNotExist(err) {
		t.Errorf("a file was left in .extracted (stat err = %v); it would be reused as a cached extraction", err)
	}
}

func TestDownloadGzipCatalogStopsAtTheSizeLimit(t *testing.T) {
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write(bytes.Repeat([]byte("A"), 1000))
	_ = zw.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(gz.Bytes())
	}))
	defer srv.Close()

	old := maxCatalogBytes
	t.Cleanup(func() { maxCatalogBytes = old })

	maxCatalogBytes = 100
	err := downloadGzipCatalog(srv.URL, filepath.Join(t.TempDir(), "catalog.xml"))
	if !errors.Is(err, utils.ErrTooLarge) {
		t.Errorf("1000 bytes over a 100 byte limit: err=%v, want ErrTooLarge", err)
	}

	maxCatalogBytes = 1000
	out := filepath.Join(t.TempDir(), "catalog.xml")
	if err := downloadGzipCatalog(srv.URL, out); err != nil {
		t.Fatalf("1000 bytes at a 1000 byte limit: %v", err)
	}
	if got, _ := os.ReadFile(out); len(got) != 1000 {
		t.Errorf("wrote %d bytes, want 1000", len(got))
	}
}
