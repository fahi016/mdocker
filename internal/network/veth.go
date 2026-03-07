package network

import (
	"fmt"
	"os/exec"
)

// VethPair holds the names of both ends of a veth pair.
type VethPair struct {
	HostEnd      string // attached to bridge on the host
	ContainerEnd string // moved into container namespace
}

// CreateVethPair creates a veth pair for a container.
// hostEnd  → stays on the host, gets attached to mdocker0 bridge
// contEnd  → gets moved inside the container's network namespace
func CreateVethPair(containerID string) (VethPair, error) {

	// Use first 6 chars of container ID to make unique names
	short := containerID[:6]
	pair := VethPair{
		HostEnd:      "veth_h_" + short,
		ContainerEnd: "veth_c_" + short,
	}

	// Create the veth pair — creating one end automatically creates both
	if err := run("ip", "link", "add",
		pair.HostEnd, "type", "veth", "peer", "name", pair.ContainerEnd); err != nil {
		return pair, fmt.Errorf("failed to create veth pair: %w", err)
	}

	// Attach the host end to the mdocker0 bridge
	if err := run("ip", "link", "set", pair.HostEnd, "master", BridgeName); err != nil {
		return pair, fmt.Errorf("failed to attach veth to bridge: %w", err)
	}

	// Bring the host end up
	if err := run("ip", "link", "set", pair.HostEnd, "up"); err != nil {
		return pair, fmt.Errorf("failed to bring host veth up: %w", err)
	}

	return pair, nil
}

// MoveVethToNamespace moves the container end of a veth pair
// into the network namespace of the given PID.
func MoveVethToNamespace(contEnd string, pid int) error {
	return run("ip", "link", "set", contEnd, "netns", fmt.Sprintf("%d", pid))
}

// CleanupVeth deletes the host end of a veth pair (the container end
// is automatically deleted when the container's namespace is destroyed).
func CleanupVeth(hostEnd string) {
	exec.Command("ip", "link", "delete", hostEnd).Run()
}
