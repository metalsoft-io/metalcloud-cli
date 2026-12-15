package firmware_catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	sdk "github.com/metalsoft-io/metalcloud-sdk-go"
)

// unsafeExternalIds are catalog-supplied names that must never be used as a path.
var unsafeExternalIds = []string{
	"",
	"..",
	"../victim.fwpkg",
	"../../.ssh/authorized_keys.fwpkg",
	"FOLDER01/../../victim.EXE",
	"/etc/cron.d/evil.fwpkg",
	`..\victim.fwpkg`,
	`FOLDER01\1\BIOS.EXE`,
}

func TestValidateBinaryExternalId(t *testing.T) {
	for _, id := range []string{
		"U30_2.90_07_20_2023.fwpkg",
		"FOLDER01234567M/1/BIOS_ABCDE_LN64_2.15.0.BIN",
		"lnvgy_fw_uefi_ive178g-3.30_anyos_32-64",
		"BIOS_X13.bin",
	} {
		if err := validateBinaryExternalId(id); err != nil {
			t.Errorf("validateBinaryExternalId(%q) = %v, want nil", id, err)
		}
	}
	for _, id := range unsafeExternalIds {
		if err := validateBinaryExternalId(id); err == nil {
			t.Errorf("validateBinaryExternalId(%q) = nil, want an error", id)
		}
	}
}

func TestRepositoryRemotePath(t *testing.T) {
	tests := []struct {
		repoSshPath, externalId, want string
	}{
		{"/srv/repo", "FOLDER01/1/BIOS.EXE", "/srv/repo/FOLDER01/1/BIOS.EXE"},
		{"/srv/repo/", "a.fwpkg", "/srv/repo/a.fwpkg"},
		{"/", "a.fwpkg", "/a.fwpkg"},
		{"", "a.fwpkg", "a.fwpkg"},
	}
	for _, tt := range tests {
		got, err := repositoryRemotePath(tt.repoSshPath, tt.externalId)
		if err != nil || got != tt.want {
			t.Errorf("repositoryRemotePath(%q, %q) = %q, %v; want %q", tt.repoSshPath, tt.externalId, got, err, tt.want)
		}
	}
	for _, id := range unsafeExternalIds {
		if got, err := repositoryRemotePath("/srv/repo", id); err == nil {
			t.Errorf("repositoryRemotePath(%q) = %q, want an error", id, got)
		}
	}
}

// TestProcessHpeCatalogDropsUnsafeExternalIds checks the catalog-level guard: a
// crafted fwrepo.json key is dropped before any binary is downloaded, uploaded
// or registered, and the safe entries are kept.
func TestProcessHpeCatalogDropsUnsafeExternalIds(t *testing.T) {
	catalogPath := filepath.Join(t.TempDir(), "fwrepo.json")
	entry := `{"deviceclass": "4b2a5a1f-0000-0000-0000-000000000000", "target": ["t1"], "version": "1.0"}`
	catalog := `{
		"good.fwpkg": ` + entry + `,
		"../../.ssh/authorized_keys.fwpkg": ` + entry + `,
		"/etc/cron.d/evil.fwpkg": ` + entry + `
	}`
	if err := os.WriteFile(catalogPath, []byte(catalog), 0644); err != nil {
		t.Fatal(err)
	}

	vc, err := NewVendorCatalogFromCreateOptions(FirmwareCatalogCreateOptions{
		Name:                   "HPE",
		Vendor:                 VendorHp,
		UpdateType:             UpdateTypeOffline,
		VendorLocalCatalogPath: catalogPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := vc.ProcessVendorCatalog(context.Background()); err != nil {
		t.Fatalf("ProcessVendorCatalog: %v", err)
	}

	got := []string{}
	for _, binary := range vc.Binaries {
		got = append(got, *binary.ExternalId)
	}
	if !slices.Equal(got, []string{"good.fwpkg"}) {
		t.Errorf("binaries kept = %v, want [good.fwpkg]", got)
	}
}

// TestDownloadBinaryStaysInsideBinariesPath checks that downloadBinary refuses
// to write outside VendorLocalBinariesPath, even if called directly with an
// unsafe ExternalId, and still writes into subdirectories for safe ones.
func TestDownloadBinaryStaysInsideBinariesPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("PAYLOAD"))
	}))
	defer server.Close()

	base := t.TempDir()
	binsDir := filepath.Join(base, "bins")
	if err := os.MkdirAll(binsDir, 0755); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(base, "victim.fwpkg")
	if err := os.WriteFile(victim, []byte("ORIGINAL"), 0644); err != nil {
		t.Fatal(err)
	}
	vc := &VendorCatalog{VendorLocalBinariesPath: binsDir}

	for _, id := range []string{"../victim.fwpkg", "../newdir/sub/created.exe", "/abs.fwpkg"} {
		binary := &sdk.FirmwareBinary{ExternalId: sdk.PtrString(id), VendorDownloadUrl: server.URL}
		if localPath, err := vc.downloadBinary(binary); err == nil {
			t.Errorf("downloadBinary(%q) wrote %q, want an error", id, localPath)
		}
	}
	if data, _ := os.ReadFile(victim); string(data) != "ORIGINAL" {
		t.Errorf("file outside the binaries path was overwritten: %q", data)
	}
	if _, err := os.Stat(filepath.Join(base, "newdir")); !os.IsNotExist(err) {
		t.Errorf("directory created outside the binaries path (stat err=%v)", err)
	}

	// A symlink inside the binaries path must not redirect the write outside it.
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(binsDir, "link")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	binary := &sdk.FirmwareBinary{ExternalId: sdk.PtrString("link/evil.fwpkg"), VendorDownloadUrl: server.URL}
	if localPath, err := vc.downloadBinary(binary); err == nil {
		t.Errorf("downloadBinary through a symlink wrote %q, want an error", localPath)
	}
	if _, err := os.Stat(filepath.Join(outside, "evil.fwpkg")); !os.IsNotExist(err) {
		t.Errorf("file written through the symlink outside the binaries path (stat err=%v)", err)
	}

	// A safe Dell-style path with subdirectories is downloaded.
	binary = &sdk.FirmwareBinary{ExternalId: sdk.PtrString("FOLDER01/1/BIOS.EXE"), VendorDownloadUrl: server.URL}
	localPath, err := vc.downloadBinary(binary)
	if err != nil {
		t.Fatalf("downloadBinary: %v", err)
	}
	if want := filepath.Join(binsDir, "FOLDER01", "1", "BIOS.EXE"); localPath != want {
		t.Errorf("localPath = %q, want %q", localPath, want)
	}
	if data, _ := os.ReadFile(localPath); string(data) != "PAYLOAD" {
		t.Errorf("downloaded content = %q, want PAYLOAD", data)
	}
}

// TestLocalBinaryPathStaysInsideBinariesDir checks the read side used for
// uploads: no ExternalId, and no symlink, may pick a file outside the directory.
func TestLocalBinaryPathStaysInsideBinariesDir(t *testing.T) {
	base := t.TempDir()
	binsDir := filepath.Join(base, "bins")
	if err := os.MkdirAll(filepath.Join(binsDir, "FOLDER01"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binsDir, "FOLDER01", "BIOS.EXE"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(base, "secret.fwpkg")
	if err := os.WriteFile(secret, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := localBinaryPath(binsDir, "FOLDER01/BIOS.EXE")
	if err != nil {
		t.Fatalf("localBinaryPath: %v", err)
	}
	resolvedBins, _ := filepath.EvalSymlinks(binsDir)
	if want := filepath.Join(resolvedBins, "FOLDER01", "BIOS.EXE"); got != want {
		t.Errorf("localBinaryPath = %q, want %q", got, want)
	}

	if got, err := localBinaryPath(binsDir, "../secret.fwpkg"); err == nil {
		t.Errorf("localBinaryPath(../secret.fwpkg) = %q, want an error", got)
	}
	if err := os.Symlink(secret, filepath.Join(binsDir, "link.fwpkg")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	if got, err := localBinaryPath(binsDir, "link.fwpkg"); err == nil {
		t.Errorf("localBinaryPath through a symlink = %q, want an error", got)
	}
}

// TestProcessSupermicroCatalogSkipsUnsafeFileName checks that a catalog file
// name pointing outside the binaries directory is skipped, not opened.
func TestProcessSupermicroCatalogSkipsUnsafeFileName(t *testing.T) {
	base := t.TempDir()
	binsDir := filepath.Join(base, "bins")
	if err := os.MkdirAll(binsDir, 0755); err != nil {
		t.Fatal(err)
	}
	// A valid package that sits outside the binaries directory.
	writeTestZip(t, filepath.Join(base, "outside.zip"), "FIRMWARE", "OUTSIDE.bin")
	writeTestZip(t, filepath.Join(binsDir, "inside.zip"), "FIRMWARE", "INSIDE.bin")

	catalogPath := filepath.Join(base, "supermicro.json")
	catalog := `{"components": [
		{"componentType": "BIOS", "model": "X13", "version": "1.0", "fileName": "inside.zip"},
		{"componentType": "BIOS", "model": "X12", "version": "1.0", "fileName": "../outside.zip"}
	]}`
	if err := os.WriteFile(catalogPath, []byte(catalog), 0644); err != nil {
		t.Fatal(err)
	}

	vc, err := NewVendorCatalogFromCreateOptions(FirmwareCatalogCreateOptions{
		Name:                    "Supermicro",
		Vendor:                  VendorSupermicro,
		UpdateType:              UpdateTypeOffline,
		VendorLocalCatalogPath:  catalogPath,
		VendorLocalBinariesPath: binsDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := vc.ProcessVendorCatalog(context.Background()); err != nil {
		t.Fatalf("ProcessVendorCatalog: %v", err)
	}

	got := []string{}
	for _, binary := range vc.Binaries {
		got = append(got, *binary.ExternalId)
	}
	if !slices.Equal(got, []string{"INSIDE.bin"}) {
		t.Errorf("binaries kept = %v, want [INSIDE.bin]", got)
	}
	if _, err := os.Stat(filepath.Join(binsDir, ".extracted", "OUTSIDE.bin")); !os.IsNotExist(err) {
		t.Errorf("package outside the binaries directory was extracted (stat err=%v)", err)
	}
}
