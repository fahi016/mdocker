package main

import (
	"fmt"
	"os"

	"mini-docker/internal/container"
	"mini-docker/internal/image"
	"mini-docker/internal/storage"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: mdocker <command>")
		return
	}

	command := os.Args[1]

	switch command {

	case "run":
		container.Run(os.Args[2:])

	case "pull":
		image.Pull(os.Args[2:])

	case "ps":
		storage.ListContainers()

	default:
		fmt.Println("unknown command:", command)
	}
}
