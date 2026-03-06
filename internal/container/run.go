package container

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func Run(args []string) {

	if os.Getuid() != 0 {
		fmt.Println("error: mdocker requires root privileges")
		fmt.Println("hint:  run with sudo ./mdocker run <image> <command>")
		os.Exit(1)
	}

	// args = [image, command, ...]
	if len(args) < 2 {
		fmt.Println("usage: mdocker run <image> <command>")
		return
	}

	imageName   := args[0]
	containerID := newID()

	fmt.Printf("Starting container %s from image %s\n", containerID[:8], imageName)

	// Prepare the container rootfs on the host side
	_, err := PrepareRootfs(containerID, imageName)
	if err != nil {
		fmt.Println("error preparing rootfs:", err)
		return
	}

	// child args: child <containerID> <command> [cmdArgs...]
	childArgs := append([]string{"child", containerID}, args[1:]...)
	cmd := exec.Command(os.Args[0], childArgs...)

	cmd.Stdin  = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWNS | syscall.CLONE_NEWUTS,
	}

	if err := cmd.Run(); err != nil {
		fmt.Println("container exited with error:", err)
	}

	// Cleanup the container rootfs after it exits
	if err := CleanupRootfs(containerID); err != nil {
		fmt.Println("warning: cleanup failed:", err)
	}
}

func Child(args []string) {

	// args = [containerID, command, ...]
	if len(args) < 2 {
		fmt.Println("error: child called with insufficient args")
		return
	}

	containerID := args[0]
	cmdArgs     := args[1:]

	// Locate the rootfs path
	rootfs := containersBase + "/" + containerID + "/rootfs"

	// chroot into the container filesystem
	if err := PivotToRootfs(rootfs); err != nil {
		fmt.Println("error pivoting rootfs:", err)
		return
	}

	// Set a container hostname
	syscall.Sethostname([]byte("container-" + containerID[:6]))

	// Find and exec the command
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
