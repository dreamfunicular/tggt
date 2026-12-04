package main

import (
	"fmt"
	"os"

	"github.com/dreamfunicular/tggt/hooking"
)

func incorrectUsage() {
	fmt.Println("Incorrect usage. \nTry 'tggt event', 'tggt add <event>', 'tggt drop <event>', etc.")
}

func main() {
	if len(os.Args) < 2 {
		incorrectUsage()
		return
	}

	switch os.Args[1] {
		case "event":
			hooking.MorningRoutineHook()
		default:
			fmt.Println("Something else")
	}
}
