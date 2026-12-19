package tasks

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

const todoMD = "/home/anna/Management/todo.md"
const todoJSON = "/home/anna/Management/todo.json"
const doneMD = "/home/anna/Management/done.md"
const doneJSON = "/home/anna/Management/done.json"

const fmtString = "Mon 2 Jan 2006 3:04 PM"

// Print a list of the top 5 tasks in the queue
func List() {
	cmd := exec.Command("head", "-n", "5", todoMD)

	var out strings.Builder
	cmd.Stdout = &out

	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
	fmt.Println("Tasks -", todoMD)
	fmt.Print(cmd.Stdout)
}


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

	insertTaskAtPos(task, -1)

	err := refreshMD()
	if err != nil {
		log.Fatal(err)
	}	
}

// Removes a number identified task from the task queue
func Rm() {
	if len(os.Args) < 3 {
		fmt.Println("Improepr usage. Use \"tggt rm <num>\"")
		os.Exit(1)
	}

	num, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	tasks, err := getTasks()
	if err != nil {
		log.Fatal(err)
	}

	if num < 0 || num >= len(tasks) {
		fmt.Printf("Item number \"%d\" is out of range! Use [0, %d] (inclusive).\n", num, len(tasks) - 1)
		os.Exit(0)
	}

	deletedTaskName := tasks[num].Name
	
	tasks = removeTask(tasks, num)

	err = setTasks(tasks)
	if err != nil {
		log.Fatal(err)
	}

	err = refreshMD()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Removed task %d: '%s'\n", num, deletedTaskName)
}

func removeTask(tasks []Task, num int) (tasksOut []Task) {
	return slices.Delete(tasks, num, num + 1)
}

// Promotes a number identified task in the task queue to the new active task
func Pick() {
	return
}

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
