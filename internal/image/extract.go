package image

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractLayer extracts a gzipped tar archive into destDir.
// This builds up the container filesystem layer by layer.
func extractLayer(tarGzPath, destDir string) error {

	f, err := os.Open(tarGzPath)
	if err != nil {
		return fmt.Errorf("open layer file: %w", err)
	}
	defer f.Close()

	// Layer files are gzip-compressed tars (.tar.gz)
	gzReader, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break // end of archive
		}
		if err != nil {
			return fmt.Errorf("tar read: %w", err)
		}

		// Security: prevent path traversal attacks (e.g. ../../etc/passwd)
		if strings.Contains(header.Name, "..") {
			continue
		}

		target := filepath.Join(destDir, header.Name)

		switch header.Typeflag {

		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(header.Mode)); err != nil {
				return fmt.Errorf("mkdir %s: %w", target, err)
			}

		case tar.TypeReg:
			// Ensure parent directory exists
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			outFile, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				return fmt.Errorf("create file %s: %w", target, err)
			}
			if _, err := io.Copy(outFile, tarReader); err != nil {
				outFile.Close()
				return fmt.Errorf("write file %s: %w", target, err)
			}
			outFile.Close()

		case tar.TypeSymlink:
			// Remove existing symlink if present before creating new one
			os.Remove(target)
			if err := os.Symlink(header.Linkname, target); err != nil {
				// Non-fatal: some symlinks may fail due to missing targets at this stage
				continue
			}

		case tar.TypeLink:
			// Hard link
			linkTarget := filepath.Join(destDir, header.Linkname)
			os.Remove(target)
			if err := os.Link(linkTarget, target); err != nil {
				continue // non-fatal
			}
		}
	}

	return nil
}
