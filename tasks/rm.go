package tasks

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

// Rm is a user command that removes a number identified task from the task queue
func Rm() {
	if len(os.Args) < 3 {
		fmt.Println("Improepr usage. Use \"tggt rm <num>\"")
		os.Exit(1)
	}

	num, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	tasks, err := getQueue()
	if err != nil {
		log.Fatal(err)
	}

	if num < 0 || num >= len(tasks) {
		fmt.Printf("Item number \"%d\" is out of range! Use [0, %d] (inclusive).\n", num, len(tasks)-1)
		os.Exit(0)
	}

	deletedTaskName := tasks[num].Name

	tasks = removeTask(tasks, num)

	err = setQueue(tasks)
	if err != nil {
		log.Fatal(err)
	}

	err = refreshMD()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Removed task %d: '%s'\n", num, deletedTaskName)
}
