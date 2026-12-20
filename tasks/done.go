package tasks

import (
	"fmt"
	"log"
	"os"
)


// Removes the active task from the task queue, logging it to the done list
func Done() {
	tasks, err := getTasks()
	if err != nil {
		log.Fatal(err)
	}

	if len(tasks) <= 1 {
		fmt.Println("No tasks in queue to complete!")
		os.Exit(0)
	}

	done, err := getDone()
	if err != nil {
		log.Fatal(err)
	}

	doneTask := tasks[0]

	tasks = removeTask(tasks, 0)
	setTasks(tasks)

	done = append(done, doneTask)
	setTasksInFile(done, doneJSON)

	err = refreshMD()
	if err != nil {
		log.Fatal(err)
	}
}
