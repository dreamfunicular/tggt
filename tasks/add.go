package tasks

import (
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Return the argument corresponding to i, using flag.Args(), prompts the user if no value was submitted, and returns defaultValue if the user leaves a blank response to the prompt
func getArgOrPromptUser(i int, fieldName string, defaultValue string) (value string) {
	if len(flag.Args()) <= i {
		fmt.Printf("%s was not specified. %s: ", fieldName, fieldName)
		fmt.Scan(value)

		if value == "" {
			return defaultValue
		}
	}

	return flag.Args()[i]
}

/* func getDueDateFromArgs() (dueDate time.Time) {
	for {
		dueDate, err := time.Parse(fmtString, getArgOrPromptUser(4, "Due Date", time.Now().Format(fmtString)))
		if err == nil {
			return dueDate
		}

		fmt.Println("Couldn't parse that time. Please try again, or leave the field blank to set the due date as now")
	}
}*/

// Parse the user-described task from the initial tggt add command
func extractTaskFromCommand() (task Task) {
	flag.Parse()

	name := getArgOrPromptUser(1, "Name", "")
	quest := getArgOrPromptUser(2, "Quest", "")
	consequence := parseConsequence(strings.ToLower(getArgOrPromptUser(3, "Consequence Level", "hi")))
	dueDate, _ := time.Parse(fmtString, getArgOrPromptUser(4, "Due Date", time.Now().Format(fmtString)))
	minutesElapsed := 0
	minutesBlocked, _ := strconv.Atoi(getArgOrPromptUser(5, "Minutes Blocked for Task", "0"))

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
