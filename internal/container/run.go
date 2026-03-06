package container

import "fmt"

func Run(args []string) {

	if len(args) < 2 {
		fmt.Println("usage: mdocker run <image> <command>")
		return
	}

	image := args[0]
	cmd := args[1]

	fmt.Println("Running container")
	fmt.Println("Image:", image)
	fmt.Println("Command:", cmd)

}
