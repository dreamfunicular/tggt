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

// Wraps getTasksFromFile for queue
func getQueue() (tasks []Task, err error) {
	return getTasksFromFile(todoJSON)
}

// Wraps getTasksFromFile for archive
func getArchive() (tasks []Task, err error) {
	return getTasksFromFile(doneJSON)
}

// Parses the named file into a tasks list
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

// Wraps setTasksInFile for queue
func setQueue(tasks []Task) (err error) {
	return setTasksInFile(tasks, todoJSON)
}

// Wraps setTasksInFile for queue
func setArchive(tasks []Task) (err error) {
	return setTasksInFile(tasks, doneJSON)
}

// Writes the passed tasks list to the named file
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
func insertTaskAtPosInQueue(task Task, pos int) {	
	tasks, err := getQueue()
	if err != nil {
		log.Fatal(err)
	}

	if pos != -1 {
		fmt.Println("Midfile insertions are not yet supported")
	}

	tasks = append(tasks, task)
	
	err = setQueue(tasks)
	if err != nil {
		log.Fatal(err)
	}
}

// Remove task num from the queue
func removeTask(tasks []Task, num int) (tasksOut []Task) {
	return slices.Delete(tasks, num, num + 1)
}

// Generate an upaated queue markdown file based on the queue json
func refreshMD() (err error) {
	tasks, err := getQueue()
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
