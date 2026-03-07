package image

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func getAuthToken(imageName string) (string, error) {

	url := fmt.Sprintf(
		"https://auth.docker.io/token?service=registry.docker.io&scope=repository:library/%s:pull",
		imageName,
	)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("auth request failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse auth response: %w", err)
	}

	if result.Token == "" {
		return "", fmt.Errorf("empty token received")
	}

	return result.Token, nil
}

type Layer struct {
	Digest string `json:"digest"`
}

// fetchManifestByDigest fetches a specific manifest using its digest.
// Used after resolving a manifest list to get the actual image manifest.
func fetchManifestByDigest(imageName, digest, token string) ([]Layer, error) {

	url := fmt.Sprintf(
		"https://registry-1.docker.io/v2/library/%s/manifests/%s",
		imageName, digest,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var manifest struct {
		Layers []Layer `json:"layers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, err
	}

	return manifest.Layers, nil
}

// getManifest fetches the image manifest from Docker Hub.
// Handles both single manifests and manifest lists (multi-platform images).
func getManifest(imageName, tag, token string) ([]Layer, error) {

	url := fmt.Sprintf(
		"https://registry-1.docker.io/v2/library/%s/manifests/%s",
		imageName, tag,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	// Accept BOTH manifest list and single manifest formats
	req.Header.Set("Accept",
		"application/vnd.docker.distribution.manifest.v2+json,"+
		"application/vnd.docker.distribution.manifest.list.v2+json,"+
		"application/vnd.oci.image.index.v1+json,"+
		"application/vnd.oci.image.manifest.v1+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("manifest request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest request returned status %d", resp.StatusCode)
	}

	// Read the raw body so we can inspect the mediaType
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Check what type of response we got
	var probe struct {
		MediaType string `json:"mediaType"`
		SchemaVersion int `json:"schemaVersion"`
		Manifests []struct {
			MediaType string `json:"mediaType"`
			Digest    string `json:"digest"`
			Platform  struct {
				OS   string `json:"os"`
				Arch string `json:"architecture"`
			} `json:"platform"`
		} `json:"manifests"`
		Layers []Layer `json:"layers"`
	}

	if err := json.Unmarshal(body, &probe); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}

	// If it's a manifest LIST — find linux/amd64 and fetch that manifest
	if len(probe.Manifests) > 0 {
		for _, m := range probe.Manifests {
			if m.Platform.OS == "linux" && m.Platform.Arch == "amd64" {
				fmt.Printf("        Resolved manifest list → linux/amd64 (%s)\n", m.Digest[:19])
				return fetchManifestByDigest(imageName, m.Digest, token)
			}
		}
		return nil, fmt.Errorf("no linux/amd64 platform found in manifest list")
	}

	// It's a single manifest — layers are directly available
	if len(probe.Layers) == 0 {
		return nil, fmt.Errorf("manifest has no layers")
	}

	return probe.Layers, nil
}

func downloadBlob(imageName, digest, token string) (string, error) {

	url := fmt.Sprintf(
		"https://registry-1.docker.io/v2/library/%s/blobs/%s",
		imageName, digest,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("blob download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("blob request returned status %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "mdocker-layer-*.tar.gz")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tmpFile.Close()

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		return "", fmt.Errorf("failed to write blob: %w", err)
	}

	return tmpFile.Name(), nil
}
