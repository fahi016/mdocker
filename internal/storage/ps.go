package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"encoding/json"
)

const containersBase = "/var/lib/mdocker/containers"

// ContainerConfig mirrors the struct from internal/container.
// We redefine it here to avoid a circular import.
type ContainerConfig struct {
	ID      string `json:"id"`
	Image   string `json:"image"`
	Command string `json:"command"`
	Status  string `json:"status"`
	Created string `json:"created"`
}

// ListContainers implements "mdocker ps" and "mdocker ps -a"
func ListContainers(args []string) {

	// Check if -a flag was passed
	showAll := false
	if len(args) > 0 && args[0] == "-a" {
		showAll = true
	}

	entries, err := os.ReadDir(containersBase)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No containers found.")
			return
		}
		fmt.Println("error reading containers directory:", err)
		return
	}

	// Collect containers that match our filter
	var containers []ContainerConfig
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		cfg, err := loadConfig(entry.Name())
		if err != nil {
			continue // skip dirs without config.json
		}

		// "mdocker ps" shows only running containers
		// "mdocker ps -a" shows all containers
		if !showAll && cfg.Status != "running" {
			continue
		}

		containers = append(containers, cfg)
	}

	if len(containers) == 0 {
		if showAll {
			fmt.Println("No containers found.")
		} else {
			fmt.Println("No running containers. Use 'mdocker ps -a' to see all containers.")
		}
		return
	}

	// Print table
	fmt.Printf("%-14s %-12s %-12s %-10s %s\n",
		"CONTAINER ID", "IMAGE", "COMMAND", "STATUS", "CREATED")
	fmt.Println("----------------------------------------------------------------------")

	for _, cfg := range containers {
		// Shorten the ID to first 12 chars — same as Docker
		shortID := cfg.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}

		fmt.Printf("%-14s %-12s %-12s %-10s %s\n",
			shortID,
			cfg.Image,
			cfg.Command,
			cfg.Status,
			cfg.Created,
		)
	}
}

// loadConfig reads config.json for a container.
func loadConfig(containerID string) (ContainerConfig, error) {
	path := filepath.Join(containersBase, containerID, "config.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return ContainerConfig{}, err
	}

	var cfg ContainerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ContainerConfig{}, err
	}

	return cfg, nil
}
