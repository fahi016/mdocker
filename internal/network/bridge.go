package network

import (
	"fmt"
	"os/exec"
)

const (
	BridgeName = "mdocker0"
	BridgeIP   = "10.0.0.1/24"
)

// SetupBridge creates the mdocker0 bridge if it doesn't already exist.
// This is the central switch all containers connect to.
func SetupBridge() error {

	// Check if bridge already exists
	err := exec.Command("ip", "link", "show", BridgeName).Run()
	if err == nil {
		// Already exists — just make sure it's up
		return exec.Command("ip", "link", "set", BridgeName, "up").Run()
	}

	// Create the bridge interface
	if err := run("ip", "link", "add", "name", BridgeName, "type", "bridge"); err != nil {
		return fmt.Errorf("failed to create bridge: %w", err)
	}

	// Assign IP address 10.0.0.1/24 to the bridge
	if err := run("ip", "addr", "add", BridgeIP, "dev", BridgeName); err != nil {
		return fmt.Errorf("failed to assign bridge IP: %w", err)
	}

	// Bring the bridge interface up
	if err := run("ip", "link", "set", BridgeName, "up"); err != nil {
		return fmt.Errorf("failed to bring bridge up: %w", err)
	}

	// Enable IP forwarding — allows packets to route between interfaces
	if err := run("sh", "-c", "echo 1 > /proc/sys/net/ipv4/ip_forward"); err != nil {
		return fmt.Errorf("failed to enable IP forwarding: %w", err)
	}

	// Set up NAT so containers can reach the internet via the host
	// This tells iptables: "masquerade packets leaving the host as the host's IP"
	if err := run("iptables", "-t", "nat", "-A", "POSTROUTING",
		"-s", "10.0.0.0/24", "!", "-o", BridgeName, "-j", "MASQUERADE"); err != nil {
		return fmt.Errorf("failed to set up NAT: %w", err)
	}

	fmt.Printf("Bridge %s created with IP %s\n", BridgeName, BridgeIP)
	return nil
}

// run executes a shell command and returns any error.
func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %s", err, out)
	}
	return nil
}
