package container

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

const imagesBase     = "/var/lib/mdocker/images"
const containersBase = "/var/lib/mdocker/containers"

// PrepareRootfs copies an image's rootfs into a fresh container directory.
// Returns the path to the container's rootfs, or an error.
func PrepareRootfs(containerID, imageName string) (string, error) {

	src := filepath.Join(imagesBase, imageName, "rootfs")
	dst := filepath.Join(containersBase, containerID, "rootfs")

	// Verify source image exists
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return "", fmt.Errorf("image not found: %s (looked in %s)", imageName, src)
	}

	// Create container rootfs directory
	if err := os.MkdirAll(dst, 0755); err != nil {
		return "", fmt.Errorf("failed to create container dir: %w", err)
	}

	// Copy the image rootfs into the container directory
	if err := copyDir(src, dst); err != nil {
		return "", fmt.Errorf("failed to copy rootfs: %w", err)
	}

	return dst, nil
}

func CleanupRootfs(containerID string) error {
	rootfs := filepath.Join(containersBase, containerID, "rootfs")

	// Unmount in reverse order
	syscall.Unmount(filepath.Join(rootfs, "proc"), 0)
	syscall.Unmount(filepath.Join(rootfs, "dev"), 0)

	return os.RemoveAll(rootfs)
}

// copyDir recursively copies src directory into dst.
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Build destination path
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)

		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}

		// Handle symlinks
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}

		return copyFile(path, target, info.Mode())
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func PivotToRootfs(rootfs string) error {

	// Ensure /proc mount point exists
	procPath := filepath.Join(rootfs, "proc")
	if err := os.MkdirAll(procPath, 0755); err != nil {
		return fmt.Errorf("failed to create /proc in rootfs: %w", err)
	}

	// Ensure /dev mount point exists
	devPath := filepath.Join(rootfs, "dev")
	if err := os.MkdirAll(devPath, 0755); err != nil {
		return fmt.Errorf("failed to create /dev in rootfs: %w", err)
	}

	// Bind mount /dev from host into container
	// This gives the container access to /dev/null, /dev/tty etc.
	if err := syscall.Mount("/dev", devPath, "", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("failed to bind mount /dev: %w", err)
	}

	// chroot into the container filesystem
	if err := syscall.Chroot(rootfs); err != nil {
		return fmt.Errorf("chroot failed: %w", err)
	}

	if err := syscall.Chdir("/"); err != nil {
		return fmt.Errorf("chdir to / failed: %w", err)
	}

	// Mount /proc inside the chroot
	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		return fmt.Errorf("mount proc failed: %w", err)
	}

	return nil
}
