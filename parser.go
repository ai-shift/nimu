package ninmu

import (
	"bufio"
	"io"
	"regexp"
)

type State string

const (
	StateCompleted State = "completed"
	StatePending   State = "pending"
	StateUnknown   State = "unknown"
)

type Task struct {
	State    State
	Username string
	Title    string
}

var taskRegex = regexp.MustCompile(`^\s*\-\s\[(.)\]\s?\@(\w+)\s?(.*)$`)

func parseState(s string) State {
	switch s {
	case "x", "X":
		return StateCompleted
	case " ":
		return StatePending
	default:
		return StateUnknown
	}
}

func ParseTasks(r io.Reader) ([]Task, error) {
	var tasks []Task
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		matches := taskRegex.FindStringSubmatch(line)

		if len(matches) == 4 {
			tasks = append(tasks, Task{
				State:    parseState(matches[1]),
				Username: matches[2],
				Title:    matches[3],
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
