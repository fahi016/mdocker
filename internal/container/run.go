package container

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"mini-docker/internal/network"
)

func Run(args []string) {

	if os.Getuid() != 0 {
		fmt.Println("error: mdocker requires root privileges")
		fmt.Println("hint:  run with sudo ./mdocker run <image> <command>")
		os.Exit(1)
	}

	if len(args) < 2 {
		fmt.Println("usage: mdocker run <image> <command>")
		return
	}

	imageName   := args[0]
	cmdArgs     := args[1:]
	containerID := newID()

	fmt.Printf("Starting container %s from image %s\n", containerID[:8], imageName)

	// Setup the mdocker0 bridge (safe to call multiple times)
	if err := network.SetupBridge(); err != nil {
		fmt.Println("error setting up bridge:", err)
		return
	}

	// Prepare rootfs
	_, err := PrepareRootfs(containerID, imageName)
	if err != nil {
		fmt.Println("error preparing rootfs:", err)
		return
	}

	// Create veth pair for this container
	veth, err := network.CreateVethPair(containerID)
	if err != nil {
		fmt.Println("error creating veth pair:", err)
		CleanupRootfs(containerID)
		return
	}

	// Write config.json
	cfg := ContainerConfig{
		ID:      containerID,
		Image:   imageName,
		Command: strings.Join(cmdArgs, " "),
		Status:  "running",
		Created: time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}
	if err := saveConfig(cfg); err != nil {
		fmt.Println("warning: failed to save container config:", err)
	}

	// Assign a container IP: 10.0.0.2 + offset based on ID
	containerIP := "10.0.0.2" // simple fixed IP for now

	// Pass network info to child via environment variables
	childArgs := append([]string{"child", containerID,
		"--veth", veth.ContainerEnd,
		"--ip", containerIP,
		"--"}, cmdArgs...)
	cmd := exec.Command(os.Args[0], childArgs...)

	cmd.Stdin  = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS  |
			syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWNET, // NEW: network namespace
	}

	// Start the child process
	if err := cmd.Start(); err != nil {
		fmt.Println("error starting container:", err)
		network.CleanupVeth(veth.HostEnd)
		CleanupRootfs(containerID)
		return
	}

	// Move the container veth end into the container's network namespace
	if err := network.MoveVethToNamespace(veth.ContainerEnd, cmd.Process.Pid); err != nil {
		fmt.Println("error moving veth to namespace:", err)
	}

	// Wait for container to finish
	if err := cmd.Wait(); err != nil {
		fmt.Println("container exited with error:", err)
	}

	// Cleanup
	network.CleanupVeth(veth.HostEnd)
	updateStatus(containerID, "stopped")
	CleanupRootfs(containerID)
}

func Child(args []string) {

	// Parse args: child <containerID> --veth <veth> --ip <ip> -- <cmd> [cmdArgs...]
	if len(args) < 2 {
		fmt.Println("error: child called with insufficient args")
		return
	}

	containerID := args[0]
	args = args[1:]

	// Parse --veth, --ip, and -- separator
	var vethName, containerIP string
	var cmdArgs []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--veth":
			i++
			vethName = args[i]
		case "--ip":
			i++
			containerIP = args[i]
		case "--":
			cmdArgs = args[i+1:]
			i = len(args) // stop loop
		}
	}

	if len(cmdArgs) == 0 {
		fmt.Println("error: no command specified")
		return
	}

	rootfs := containersBase + "/" + containerID + "/rootfs"

	if err := PivotToRootfs(rootfs); err != nil {
		fmt.Println("error pivoting rootfs:", err)
		return
	}

	syscall.Sethostname([]byte("container-" + containerID[:6]))

	// Configure network inside the container namespace
	if vethName != "" && containerIP != "" {
		if err := network.ConfigureContainerNetwork(vethName, containerIP); err != nil {
			fmt.Println("warning: network setup failed:", err)
		}
	}

	path, err := exec.LookPath(cmdArgs[0])
	if err != nil {
		syscall.Unmount("/proc", 0)
		fmt.Println("error finding command:", err)
		return
	}

	err = syscall.Exec(path, cmdArgs, os.Environ())
	if err != nil {
		syscall.Unmount("/proc", 0)
		fmt.Println("error executing command:", err)
	}
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
