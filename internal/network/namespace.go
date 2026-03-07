package network

import (
	"fmt"
)

// ConfigureContainerNetwork sets up networking inside a container.
// It must be called from INSIDE the container's network namespace.
// contIface = the veth interface name inside the container
// ip        = the IP to assign (e.g. "10.0.0.2")
func ConfigureContainerNetwork(contIface, ip string) error {

	// Rename the veth interface to "eth0" inside the container
	if err := run("ip", "link", "set", contIface, "name", "eth0"); err != nil {
		return fmt.Errorf("failed to rename interface: %w", err)
	}

	// Assign the IP address
	if err := run("ip", "addr", "add", ip+"/24", "dev", "eth0"); err != nil {
		return fmt.Errorf("failed to assign IP: %w", err)
	}

	// Bring up eth0
	if err := run("ip", "link", "set", "eth0", "up"); err != nil {
		return fmt.Errorf("failed to bring eth0 up: %w", err)
	}

	// Bring up loopback (needed for localhost to work)
	if err := run("ip", "link", "set", "lo", "up"); err != nil {
		return fmt.Errorf("failed to bring lo up: %w", err)
	}

	// Set default route via bridge IP (10.0.0.1 = gateway)
	if err := run("ip", "route", "add", "default", "via", "10.0.0.1"); err != nil {
		return fmt.Errorf("failed to set default route: %w", err)
	}

	return nil
}
