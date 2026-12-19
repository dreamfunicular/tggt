package tasks

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const todoMD = "/home/anna/Management/todo.md"
const todoJSON = "/home/anna/Management/todo.json"
const fmtString = "Mon 2 Jan 2006 3:04 PM"

// Output to stdout a list of current top 5 pending tasks
func List() {
	cmd := exec.Command("head", "-n", "5", todoMD)

	var out strings.Builder
	cmd.Stdout = &out

	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
		os.Exit(0)
	}
	
	fmt.Println("Tasks -", todoMD)
	fmt.Print(cmd.Stdout)
}


// Adds a task to todoJSON
func Add() {
	if len(os.Args) < 7 {
		fmt.Println("Improper usage. Use \"tggt add '<name>' '<quest>' '<consequence>' '<due date>' '<minutes blocked>'\"")
		os.Exit(0)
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

	insertTaskAtPos(task, -1)

	err := refreshMD()
	if err != nil {
		log.Fatal(err)
	}	
}
