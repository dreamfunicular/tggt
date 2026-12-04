package hooking

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Returns 5:00 AM on the current day, as a timestamp.
func getStartOfDay() (startOfDay time.Time) {
	return time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 5, 0, 0, 0, time.FixedZone("UTC-5", -5 * 60 * 60))
}

// Returns whether the given eventName has occurred since the start of the day, as recorded in dailyEvents.json.
func eventOccurredToday(eventName string) (occurred bool) {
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

	lastOccurrence, err := time.Parse(time.RFC3339, dailyEvents[eventName])
	if err != nil {
		fmt.Println(err)
		return false
	}

	if lastOccurrence.Before(getStartOfDay()) {
		return false
	}

	return true
}

func MorningRoutineHook() {
	if eventOccurredToday("morningRoutine") {
		fmt.Println("Welcome back!")
		return
	}

	fmt.Println("Good morning!")
}

