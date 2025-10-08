package ninmu

import (
	"bufio"
	"io"
	"regexp"
)

type Task struct {
	State    string
	Username string
	Title    string
}

var taskRegex = regexp.MustCompile(`^\s*\-\s\[(.)\]\s?\@(\w+)\s?(.*)$`)

func ParseTasks(r io.Reader) ([]Task, error) {
	var tasks []Task
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		matches := taskRegex.FindStringSubmatch(line)

		if len(matches) == 4 {
			tasks = append(tasks, Task{
				State:    matches[1],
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
