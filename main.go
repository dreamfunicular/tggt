// Package main provides the entrypoint for the program, delegating to one of several command methods based on the passed subcommand
package main

import (
	"fmt"
	"os"

	"github.com/dreamfunicular/tggt/hooking"
	"github.com/dreamfunicular/tggt/tasks"
)

func incorrectUsage() {
	var rejectedSubcommand string
	if len(os.Args) < 2 {
		rejectedSubcommand = ""
	} else {
		rejectedSubcommand = os.Args[1]
	}
	fmt.Printf("Incorrect usage. No subcommand found '%s' \nTry 'list', 'add <task description>', 'done', 'pick <task number>', 'rm <task number>', or 'event <event name>'.\n", rejectedSubcommand)
	os.Exit(0)
}

func main() {
	if len(os.Args) < 2 {
		incorrectUsage()
	}

	subcommand := os.Args[1]

	switch subcommand {
	case "add":
		tasks.Add()
	case "event":
		hooking.MorningRoutineHook()
	case "done":
		tasks.Done()
	case "list":
		tasks.List()
	case "pick":
		tasks.Pick()
	case "rm":
		tasks.Rm()
	default:
		incorrectUsage()
	}
}
