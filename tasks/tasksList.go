package tasks

import (
	"encoding/json"
	"os"
	"log"
	"fmt"
	"slices"
	"strings"
)

const todoMD = "/home/anna/Management/todo.md"
const todoJSON = "/home/anna/Management/todo.json"
const doneMD = "/home/anna/Management/done.md"
const doneJSON = "/home/anna/Management/done.json"

func getTasks() (tasks []Task, err error) {
	return getTasksFromFile(todoJSON)
}

func getDone() (tasks []Task, err error) {
	return getTasksFromFile(doneJSON)
}

func getTasksFromFile(fileName string) (tasks []Task, err error) {
	f, err := os.Open(fileName)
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
	return setTasksInFile(tasks, todoJSON)
}

func setDone(tasks []Task) (err error) {
	return setTasksInFile(tasks, doneJSON)
}

func setTasksInFile(tasks []Task, fileName string) (err error) {
	b, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		log.Fatal(err)
		return err
	}

	err = os.WriteFile(fileName, b, 0666)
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
		fmt.Println("Midfile insertions are not yet supported")
	}

	tasks = append(tasks, task)
	
	err = setTasks(tasks)
	if err != nil {
		log.Fatal(err)
	}
}

func removeTask(tasks []Task, num int) (tasksOut []Task) {
	return slices.Delete(tasks, num, num + 1)
}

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

	str := strings.Join(taskStrings, "\n")

	err = os.WriteFile(todoMD, []byte(str), 0666)
	if err != nil {
		log.Fatal(err)
		return err
	}

	return nil
}
