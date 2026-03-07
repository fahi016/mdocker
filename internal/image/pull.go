package image

import (
	"fmt"
	"os"
	"path/filepath"
)

const imagesBase = "/var/lib/mdocker/images"

func Pull(args []string) {

	if len(args) < 1 {
		fmt.Println("usage: mdocker pull <image>")
		return
	}

	imageName := args[0]
	tag       := "latest"

	rootfs := filepath.Join(imagesBase, imageName, "rootfs")

	// Skip if already pulled
	if _, err := os.Stat(rootfs); err == nil {
		fmt.Printf("Image %s already exists, skipping pull\n", imageName)
		return
	}

	fmt.Printf("Pulling %s:%s from Docker Hub...\n", imageName, tag)

	// Step 1 — Get auth token
	fmt.Println("  [1/4] Authenticating...")
	token, err := getAuthToken(imageName)
	if err != nil {
		fmt.Println("error getting auth token:", err)
		return
	}

	// Step 2 — Get manifest (list of layers)
	fmt.Println("  [2/4] Fetching manifest...")
	layers, err := getManifest(imageName, tag, token)
	if err != nil {
		fmt.Println("error getting manifest:", err)
		return
	}
	fmt.Printf("        Found %d layer(s)\n", len(layers))

	// Create rootfs directory
	if err := os.MkdirAll(rootfs, 0755); err != nil {
		fmt.Println("error creating rootfs dir:", err)
		return
	}

	// Steps 3 & 4 — Download and extract each layer
	layerDigests := []string{}
	for i, layer := range layers {
		fmt.Printf("  [3/4] Downloading layer %d/%d: %s...\n", i+1, len(layers), layer.Digest[:19])

		blobPath, err := downloadBlob(imageName, layer.Digest, token)
		if err != nil {
			fmt.Println("error downloading layer:", err)
			os.RemoveAll(rootfs)
			return
		}

		fmt.Printf("  [4/4] Extracting layer %d/%d...\n", i+1, len(layers))
		if err := extractLayer(blobPath, rootfs); err != nil {
			fmt.Println("error extracting layer:", err)
			os.Remove(blobPath)
			os.RemoveAll(rootfs)
			return
		}

		os.Remove(blobPath)
		layerDigests = append(layerDigests, layer.Digest)
	}

	// Calculate total size of the rootfs
	size, _ := dirSize(rootfs)

	// Save metadata.json
	meta := ImageMeta{
		Name:    imageName,
		Tag:     tag,
		Layers:  layerDigests,
		Created: NowString(),
		Size:    size,
	}
	if err := SaveMetadata(meta); err != nil {
		fmt.Println("warning: failed to save metadata:", err)
	}

	fmt.Printf("\nSuccessfully pulled %s:%s\n", imageName, tag)
	fmt.Printf("Size:      %s\n", formatSize(size))
	fmt.Printf("Layers:    %d\n", len(layerDigests))
	fmt.Printf("Stored at: %s\n", rootfs)
}
