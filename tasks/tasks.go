package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const todoFile = "/home/anna/Management/todo.md"
const doneFile = "/home/anna/Management/done.md"
const fmtString = "Mon 2 Jan 2006 3:04 PM"

type Consequence int

const (
	Lo Consequence = 0
	Md Consequence = 1
	Hi Consequence = 2
)

func parseConsequence(str string) (consequence Consequence) {
	consequenceMap := map[string]Consequence {
		"lo": Lo,
		"md": Md,
		"hi": Hi,
	}
	
	return consequenceMap[str]
}

func (c Consequence) String() (str string) {
	switch c {
	case Lo:
		return "Lo"
	case Md:
		return "Md"
	case Hi:
		return "Hi"
	default:
		return "-"
	}
}

type Task struct {
	Name string;
	Quest string;
	Consequence Consequence;
	DueDate time.Time;
	MinutesElapsed int;
	MinutesBlocked int;
}

func (task Task) String() (str string) {
	return fmt.Sprintf("**%s**\t\t\t%s\t[%s]\t(%s)\t<%s/%s>", task.Name, task.Quest, task.Consequence, task.DueDate.Format(fmtString), clockTime(task.MinutesElapsed), clockTime(task.MinutesBlocked))
}

func clockTime(minutes int) (clockTime string) {
	return fmt.Sprintf("%02d:%02d", minutes / 60, minutes % 60)
}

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
	fmt.Print(cmd.Stdout)
}

// Adds the task to the bottom of todo.md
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

	cmd := exec.Command("sed", "-i", "3i\\" + task.String(), todoFile)

	var out strings.Builder
	var errs strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errs
	
	err := cmd.Run()
	if err != nil {
		fmt.Println("err:", err)
		fmt.Print("ERROR \nstdout from command execution: \n", cmd.Stdout)
		fmt.Print("stderr: \n", cmd.Stderr)
		os.Exit(0)
	}

	fmt.Print(cmd.Stdout)
	fmt.Print(cmd.Stderr)
}
