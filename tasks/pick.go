package tasks

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

// Pick is a user command to promote a idx identified task in the task queue to the new active task
func Pick() {
	if len(os.Args) < 3 {
		fmt.Println("Insufficient arguments")
		os.Exit(0)
	}

	idx, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	tasks, err := getQueue()
	if err != nil {
		log.Fatal(err)
	}

	if idx >= len(tasks) {
		fmt.Printf("Task %d is out of range. Try idx in [1, %d]\n", idx, len(tasks))
		os.Exit(0)
	}

	pickedTask := tasks[idx]

	tasks = removeTask(tasks, idx)

	tasks, err = insertTask(tasks, pickedTask, 0)
	if err != nil {
		log.Fatal(err)
	}

	err = setQueue(tasks)
	if err != nil {
		log.Fatal(err)
	}

	err = refreshMD()

	if err != nil {
		log.Fatal(err)
	}
}
