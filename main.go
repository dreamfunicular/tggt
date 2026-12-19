package main

import (
	"fmt"
	"os"

	"github.com/dreamfunicular/tggt/hooking"
	"github.com/dreamfunicular/tggt/tasks"
)

func incorrectUsage() {
	fmt.Println("Incorrect usage. \nTry 'tggt event', 'tggt add <event>', 'tggt drop <event>', etc.")
}

func main() {
	if len(os.Args) < 2 {
		incorrectUsage()
		return
	}

	subcommand := os.Args[1]

	switch subcommand {
		case "add":
			tasks.Add()
		case "list":
			tasks.List()
		case "rm":
			tasks.Rm()
		case "pick":
			tasks.Pick()
		case "done":
			tasks.Done()
		case "event":
			hooking.MorningRoutineHook()
		default:
			fmt.Println("Something else")
	}
}
