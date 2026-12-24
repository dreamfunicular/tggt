package tasks

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Parse the user-described task from the initial tggt add command
func extractTaskFromCommand() (task Task) {
	flag.Parse()

	if len(flag.Args()) < 6 {
		fmt.Println("Improper usage. Use \"tggt add '<name>' '<quest>' '<consequence>' '<due date>' '<minutes blocked>'\"")
		os.Exit(1)
	}

	name := flag.Args()[1]
	quest := flag.Args()[2]
	consequence := parseConsequence(strings.ToLower(flag.Args()[3]))
	dueDate, _ := time.Parse(fmtString, flag.Args()[4])
	minutesElapsed := 0
	minutesBlocked, _ := strconv.Atoi(flag.Args()[5])

	task = Task{
		Name:           name,
		Quest:          quest,
		Consequence:    consequence,
		DueDate:        dueDate,
		MinutesElapsed: minutesElapsed,
		MinutesBlocked: minutesBlocked,
	}

	return task
}

// Add is a command to add a task to the queue. The user can describe it in their command. Undescribed fields will thne be prompted for.
func Add() {
	task := extractTaskFromCommand()

	tasks, err := getQueue()
	if err != nil {
		log.Fatal(err)
	}

	tasks, err = insertTask(tasks, task, -1)

	err = setQueue(tasks)
	if err != nil {
		log.Fatal(err)
	}

	err = refreshMD()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Added task '%s'.\n", task.Name)
}
