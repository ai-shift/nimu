package ninmu

import (
	"strings"
	"testing"
)

func TestParseTasks(t *testing.T) {
	markdown := `# My Todo List

Some regular text that should be ignored.

- [x] @alice Completed the first task
- [ ] @bob Work on the second task
  - [!] @charlie Fix the critical bug
- [?] @dave Review the pull request
   - [x] @eve Deploy to production

Random text in between.

- [ ] @frank Implement new feature

Not a task line
- Invalid task without checkbox
`

	reader := strings.NewReader(markdown)
	tasks, err := ParseTasks(reader)

	if err != nil {
		t.Fatalf("ParseTasks returned error: %v", err)
	}

	expected := []Task{
		{State: StateCompleted, Username: "alice", Title: "Completed the first task"},
		{State: StatePending, Username: "bob", Title: "Work on the second task"},
		{State: StateUnknown, Username: "charlie", Title: "Fix the critical bug"},
		{State: StateUnknown, Username: "dave", Title: "Review the pull request"},
		{State: StateCompleted, Username: "eve", Title: "Deploy to production"},
		{State: StatePending, Username: "frank", Title: "Implement new feature"},
	}

	if len(tasks) != len(expected) {
		t.Fatalf("Expected %d tasks, got %d", len(expected), len(tasks))
	}

	for i, task := range tasks {
		if task.State != expected[i].State {
			t.Errorf("Task %d: expected state '%s', got '%s'", i, expected[i].State, task.State)
		}
		if task.Username != expected[i].Username {
			t.Errorf("Task %d: expected username '%s', got '%s'", i, expected[i].Username, task.Username)
		}
		if task.Title != expected[i].Title {
			t.Errorf("Task %d: expected title '%s', got '%s'", i, expected[i].Title, task.Title)
		}
	}
}

func TestParseTasksEmpty(t *testing.T) {
	markdown := `# Empty List

No tasks here.
Just some text.
`

	reader := strings.NewReader(markdown)
	tasks, err := ParseTasks(reader)

	if err != nil {
		t.Fatalf("ParseTasks returned error: %v", err)
	}

	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(tasks))
	}
}

func TestParseTasksVariousFormats(t *testing.T) {
	markdown := `- [x]@user1 No space after checkbox
- [ ] @user2 Normal format
- [*] @user3 One space
	- [-] @user4 Tab indentation
`

	reader := strings.NewReader(markdown)
	tasks, err := ParseTasks(reader)

	if err != nil {
		t.Fatalf("ParseTasks returned error: %v", err)
	}

	expected := []Task{
		{State: StateCompleted, Username: "user1", Title: "No space after checkbox"},
		{State: StatePending, Username: "user2", Title: "Normal format"},
		{State: StateUnknown, Username: "user3", Title: "One space"},
		{State: StateUnknown, Username: "user4", Title: "Tab indentation"},
	}

	if len(tasks) != len(expected) {
		t.Fatalf("Expected %d tasks, got %d", len(expected), len(tasks))
	}

	for i, task := range tasks {
		if task.State != expected[i].State {
			t.Errorf("Task %d: expected state '%s', got '%s'", i, expected[i].State, task.State)
		}
		if task.Username != expected[i].Username {
			t.Errorf("Task %d: expected username '%s', got '%s'", i, expected[i].Username, task.Username)
		}
		if task.Title != expected[i].Title {
			t.Errorf("Task %d: expected title '%s', got '%s'", i, expected[i].Title, task.Title)
		}
	}
}
