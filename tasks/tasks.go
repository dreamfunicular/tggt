package tasks

import (
	"encoding/json"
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
	return fmt.Sprintf("*%s*\t\t\t%s\t[%s]\t(%s)\t<%s/%s>", task.Name, task.Quest, task.Consequence, task.DueDate.Format(fmtString), clockTime(task.MinutesElapsed), clockTime(task.MinutesBlocked))
}

func clockTime(minutes int) (clockTime string) {
	return fmt.Sprintf("%02d:%02d", minutes / 60, minutes % 60)
}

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

func getTasks() (tasks []Task, err error) {
	f, err := os.Open(todoJSON)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	
	b := make([]byte, fileInfo.Size())
	_, err = f.Read(b)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	err = json.Unmarshal(b, &tasks)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	return tasks, nil
}

func setTasks(tasks []Task) (err error) {
	b, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		log.Fatal(err)
		return err
	}

	err = os.WriteFile(todoJSON, b, 0666)
	if err != nil {
		log.Fatal(err)
		return err
	}

	return nil
}

// Insert the task into the todoJSON the one-indexed position number.
func insertTaskAtPos(task Task, pos int) {	
	tasks, err := getTasks()
	if err != nil {
		log.Fatal(err)
	}

	if pos != -1 {
		fmt.Println("Inserting a task in the middle of the list is not yet supported")
	}

	tasks = append(tasks, task)

	err = setTasks(tasks)
	if err != nil {
		log.Fatal(err)
	}
}

// Updates the todoMD file with formatted outputs of todoJSON
func refreshMD() (err error) {
	tasks, err := getTasks()

	if err != nil {
		log.Fatal(err)
		return err
	}

	taskStrings := make([]string, len(tasks))
	for i := 0; i < len(tasks); i++ {
		taskStrings[i] = tasks[i].String()
	}

	b := []byte(strings.Join(taskStrings, "\n"))
	err = os.WriteFile(todoMD, b, 0666)
	if err != nil {
		log.Fatal(err)
		return err
	}

	return nil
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
