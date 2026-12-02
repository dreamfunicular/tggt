package main

import (
	"fmt"
	"os"
	"time"
	"encoding/json"
	"strconv"
)

// Returns the user-configured "daybreak" time for the current day.
func getStartOfDay() (startOfDay int64) {
	return time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 5, 0, 0, 0, time.FixedZone("UTC-5", -5 * 60 * 60)).Unix()
}

func morningRoutineIsCompleted() (isCompleted bool) {
	file, err := os.ReadFile("/home/anna/.local/share/tggt/dailyEvents.json")

	if err != nil {
		fmt.Println("Error opening daily record file")
		return false
	}

	dailyEvents := make(map[string]string)
	err = json.Unmarshal(file, &dailyEvents)
	if err != nil {
		fmt.Println(err)
		return false
	}

	lastLoggedIn, err := strconv.ParseInt(dailyEvents["loggedIn"], 10, 64)
	if err != nil {
		fmt.Println(err)
		return false
	}
	startOfDay := getStartOfDay()

	if lastLoggedIn < startOfDay {
		return false
	}

	return true
}

func morningRoutineHook() {
	if morningRoutineIsCompleted() {
		fmt.Println("Welcome back!")
		return
	}

	fmt.Println("Good morning!")
}

func main() {
	morningRoutineHook()
}
