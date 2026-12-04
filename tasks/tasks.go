package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func List() {
	cmd := exec.Command("echo", "hi!")

	var out strings.Builder
	cmd.Stdout = &out

	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
		os.Exit(0)
	}

	fmt.Println(out.String())
}
