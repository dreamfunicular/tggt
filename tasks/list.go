package tasks

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
)

// List prints a list of the top 5 tasks in the queue, as described in queueMD
func List() {
	cmd := exec.Command("head", "-n", "5", todoMD)

	var out strings.Builder
	cmd.Stdout = &out

	err := cmd.Run()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Tasks -", todoMD)
	fmt.Print(cmd.Stdout)
}
