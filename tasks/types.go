// Package tasks provides the command processing and business logic for tggt's task-tracking system
package tasks

import (
	"fmt"
	"time"
)

const fmtString = "Mon 2 Jan 2006 3:04 PM"

// Consequence is an enum for the three levels of "importance" a task can have, "Hi", "Md", or "Lo"
type Consequence int

// Low, medium, and high levels of importance.
const (
	Lo Consequence = 0
	Md Consequence = 1
	Hi Consequence = 2
)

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

func parseConsequence(str string) (consequence Consequence) {
	consequenceMap := map[string]Consequence{
		"lo": Lo,
		"md": Md,
		"hi": Hi,
	}

	return consequenceMap[str]
}

// Task describes tasks as tracked by tggt, endeavors that the user has resolved to put effort into.
type Task struct {
	Name           string
	Quest          string
	Consequence    Consequence
	DueDate        time.Time
	MinutesElapsed int
	MinutesBlocked int
}

func (task Task) String() (str string) {
	return fmt.Sprintf("%-32s\t%s\t[%s]\t(%s)\t<%s/%s> ", task.Name, task.Quest, task.Consequence, task.DueDate.Format(fmtString), clockTime(task.MinutesElapsed), clockTime(task.MinutesBlocked))
}

func clockTime(minutes int) (clockTime string) {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}
