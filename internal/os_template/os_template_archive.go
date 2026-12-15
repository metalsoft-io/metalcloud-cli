package os_template

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/metalsoft-io/metalcloud-cli/pkg/utils"
)

// maxExtractBytes caps the total size extractZip writes, so a small crafted archive cannot fill the
// disk. A variable so tests can lower it.
var maxExtractBytes int64 = 2 << 30 // 2 GiB

func createZip(sourceDir, outputPath string) error {
	outFile, err := os.Create(outputPath) // #nosec G304 -- output path chosen by the CLI user
	if err != nil {
		return fmt.Errorf("failed to create archive file: %w", err)
	}
	defer outFile.Close()

	zipWriter := zip.NewWriter(outFile)
	defer zipWriter.Close()

	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if path == sourceDir {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		relPath = filepath.ToSlash(relPath)

		if info.IsDir() {
			relPath += "/"
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = relPath
		header.Method = zip.Deflate

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path) // #nosec G122,G304 -- walks the temp dir the CLI created itself
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})
}

func extractZip(archivePath, targetDir string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer reader.Close()

	remaining := maxExtractBytes
	for _, file := range reader.File {
		// Path traversal protection
		cleanName := filepath.Clean(file.Name)
		if strings.HasPrefix(cleanName, "..") || filepath.IsAbs(cleanName) {
			return fmt.Errorf("invalid path in archive: %s", file.Name)
		}

		targetPath := filepath.Join(targetDir, cleanName)
		if !strings.HasPrefix(targetPath, filepath.Clean(targetDir)+string(os.PathSeparator)) && targetPath != filepath.Clean(targetDir) {
			return fmt.Errorf("path traversal detected: %s", file.Name)
		}

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil { // #nosec G301 -- extracted into the CLI's temp dir
				return fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil { // #nosec G301 -- extracted into the CLI's temp dir
			return fmt.Errorf("failed to create parent directory: %w", err)
		}

		rc, err := file.Open()
		if err != nil {
			return fmt.Errorf("failed to open file in archive: %w", err)
		}

		outFile, err := os.Create(targetPath) // #nosec G304 -- targetPath is checked against targetDir above
		if err != nil {
			rc.Close() // #nosec G104 -- read side, on an error path already returning
			return fmt.Errorf("failed to create file: %w", err)
		}

		written, err := utils.CopyLimited(outFile, rc, remaining)
		remaining -= written
		if err != nil {
			outFile.Close() // #nosec G104 -- error path already returning the copy error
			rc.Close()      // #nosec G104 -- read side, on an error path already returning
			return fmt.Errorf("failed to write file: %w", err)
		}
		rc.Close() // #nosec G104 -- read side of the zip entry
		if err := outFile.Close(); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
	}

	return nil
}

// validateAssetFileName rejects asset file names that would resolve outside the archive's assets
// directory. The names come from template.yaml on import and from the server on export, so neither
// is trusted: a name such as "../../home/user/.ssh/id_ed25519" would otherwise read (import) or
// overwrite (export) arbitrary files on the user's machine.
func validateAssetFileName(name string) error {
	if !filepath.IsLocal(name) || filepath.Clean(name) == "." {
		return fmt.Errorf("invalid asset file name %q: must be a relative path inside the assets directory", name)
	}
	return nil
}
