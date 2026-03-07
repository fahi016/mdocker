package container

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ContainerConfig holds metadata about a single container.
// Saved to /var/lib/mdocker/containers/<id>/config.json
type ContainerConfig struct {
	ID      string `json:"id"`
	Image   string `json:"image"`
	Command string `json:"command"`
	Status  string `json:"status"`
	Created string `json:"created"`
}

// saveConfig writes the container config to config.json
func saveConfig(cfg ContainerConfig) error {

	dir := filepath.Join(containersBase, cfg.ID)

	// Make sure the container directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create container dir: %w", err)
	}

	path := filepath.Join(dir, "config.json")

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

// updateStatus loads the config, changes the status field, and saves it back.
func updateStatus(containerID, status string) error {

	path := filepath.Join(containersBase, containerID, "config.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config not found: %w", err)
	}

	var cfg ContainerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	cfg.Status = status

	updated, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, updated, 0644)
}

// LoadConfig reads config.json for a given container ID.
func LoadConfig(containerID string) (ContainerConfig, error) {

	path := filepath.Join(containersBase, containerID, "config.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return ContainerConfig{}, fmt.Errorf("config not found for container %s", containerID)
	}

	var cfg ContainerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ContainerConfig{}, fmt.Errorf("failed to parse config: %w", err)
	}

	return cfg, nil
}
