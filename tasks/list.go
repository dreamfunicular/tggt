package tasks

import (
	"os/exec"
	"fmt"
	"os"
	"strings"
)

// Print a list of the top 5 tasks in the queue
func List() {
	cmd := exec.Command("head", "-n", "5", todoMD)

	var out strings.Builder
	cmd.Stdout = &out

	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
	fmt.Println("Tasks -", todoMD)
	fmt.Print(cmd.Stdout)
}

