package tasks

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Adds a task to the task queue
func Add() {
	if len(os.Args) < 7 {
		fmt.Println("Improper usage. Use \"tggt add '<name>' '<quest>' '<consequence>' '<due date>' '<minutes blocked>'\"")
		os.Exit(1)
	}

	name := os.Args[2]
	quest := os.Args[3]
	consequence := parseConsequence(strings.ToLower(os.Args[4]))
	dueDate, _ := time.Parse(fmtString, os.Args[5])
	minutesElapsed := 0
	minutesBlocked, _ := strconv.Atoi(os.Args[6])

	task := Task {
		Name: name,
		Quest: quest,
		Consequence: consequence,
		DueDate: dueDate,
		MinutesElapsed: minutesElapsed,
		MinutesBlocked: minutesBlocked,
	}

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
}

