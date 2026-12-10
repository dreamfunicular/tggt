package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Consequence int

const (
	Lo Consequence = 0
	Md Consequence = 1
	Hi Consequence = 2
)

type Task struct {
	Name string;
	Quest string;
	Consequence Consequence;
	DueDate time.Time;
	MinutesElapsed int;
	MinutesBlocked int;
}

const todoFile = "/home/anna/Management/todo.md"
const doneFile = "/home/anna/Management/done.md"

// Output to stdout a list of current top 5 pending tasks
func List() {
	cmd := exec.Command("head", "-n", "5", todoFile)

	var out strings.Builder
	cmd.Stdout = &out

	err := cmd.Run()

	if err != nil {
		fmt.Println(err)
		os.Exit(0)
	}
	
	fmt.Println("Tasks -", todoFile)
	fmt.Println(cmd.Stdout)
}

func clockTime(minutes int) (clockTime string) {
	return fmt.Sprintf("%d:%s", minutes / 60, minutes % 60)
}

func taskToStr(task Task) (str string) {
	return fmt.Sprintf("**%s**\t\t%s [%s] (%t)\t<%s/%s>\n", task.Name, task.Quest, task.Consequence, task.DueDate.Format("unix"), clockTime(task.MinutesElapsed), clockTime(task.MinutesBlocked))
}

func parseConsequence(str string) (consequence Consequence) {
	consequenceMap := map[string]Consequence {
		"lo": Lo,
		"md": Md,
		"Hi": Hi,
	}
	
	return consequenceMap[str]
}

// Adds the task to the bottom of todo.md
func Add() {
	if len(os.Args) < 7 {
		fmt.Println("Improper usage. Use \"tggt add '<name>' '<quest>' '<consequence>' '<due date>' '<minutes blocked>'\"")
		os.Exit(0)
	}

	name := os.Args[2]
	quest := os.Args[3]
	consequence := parseConsequence(os.Args[4])
	dueDate, _ := time.Parse("25 August 1921 4:20 PM", os.Args[5])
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

	fmt.Println(taskToStr(task))
}
