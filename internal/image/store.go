package image

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ImageMeta holds metadata about a pulled image.
// This is what gets saved to metadata.json.
type ImageMeta struct {
	Name    string   `json:"name"`
	Tag     string   `json:"tag"`
	Layers  []string `json:"layers"`
	Created string   `json:"created"`
	Size    int64    `json:"size"`
}

// SaveMetadata writes image metadata to
// /var/lib/mdocker/images/<name>/metadata.json
func SaveMetadata(meta ImageMeta) error {

	path := filepath.Join(imagesBase, meta.Name, "metadata.json")

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode metadata: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write metadata: %w", err)
	}

	return nil
}

// LoadMetadata reads metadata.json for a given image.
func LoadMetadata(imageName string) (ImageMeta, error) {

	path := filepath.Join(imagesBase, imageName, "metadata.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return ImageMeta{}, fmt.Errorf("metadata not found for image %s", imageName)
	}

	var meta ImageMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return ImageMeta{}, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return meta, nil
}

// ListImages prints all pulled images in a table — like "docker images"
func ListImages() {

	entries, err := os.ReadDir(imagesBase)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No images pulled yet.")
			return
		}
		fmt.Println("error reading images directory:", err)
		return
	}

	if len(entries) == 0 {
		fmt.Println("No images pulled yet.")
		return
	}

	// Print table header
	fmt.Printf("%-20s %-10s %-15s %s\n", "IMAGE", "TAG", "SIZE", "CREATED")
	fmt.Println("--------------------------------------------------------------")

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		meta, err := LoadMetadata(entry.Name())
		if err != nil {
			// Image exists but has no metadata (e.g. manually downloaded in Phase 3)
			fmt.Printf("%-20s %-10s %-15s %s\n", entry.Name(), "unknown", "unknown", "unknown")
			continue
		}

		// Format size: show in MB if large, KB if small
		sizeStr := formatSize(meta.Size)

		fmt.Printf("%-20s %-10s %-15s %s\n",
			meta.Name,
			meta.Tag,
			sizeStr,
			meta.Created,
		)
	}
}

// formatSize converts bytes to a human-readable string.
func formatSize(bytes int64) string {
	if bytes == 0 {
		return "unknown"
	}
	mb := float64(bytes) / (1024 * 1024)
	if mb >= 1 {
		return fmt.Sprintf("%.1f MB", mb)
	}
	kb := float64(bytes) / 1024
	return fmt.Sprintf("%.1f KB", kb)
}

// dirSize calculates the total size of a directory recursively.
func dirSize(path string) (int64, error) {
	var total int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total, err
}

// NowString returns the current time as a formatted string.
func NowString() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}
