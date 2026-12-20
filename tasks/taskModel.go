package tasks

import (
	"fmt"
	"time"
)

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

