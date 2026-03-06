package image

import "fmt"

func Pull(args []string) {

	if len(args) < 1 {
		fmt.Println("usage: mdocker pull <image>")
		return
	}

	image := args[0]

	fmt.Println("Pulling image:", image)

}
