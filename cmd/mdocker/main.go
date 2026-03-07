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

	switch os.Args[1] {

	case "run":
		container.Run(os.Args[2:])

	case "child":
		container.Child(os.Args[2:])

	case "pull":
		image.Pull(os.Args[2:])
		
	case "images":
    		image.ListImages()

	case "ps":
    		storage.ListContainers(os.Args[2:])

	default:
		fmt.Println("unknown command:", os.Args[1])
	}
}
