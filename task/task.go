package task

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound      = errors.New("task not found")
	ErrEmptyTitle    = errors.New("task title cannot be empty")
	ErrInvalidFilter = errors.New("invalid filter")
)

const (
	FilterAll     = "all"
	FilterPending = "pending"
	FilterDone    = "done"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type List struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

func (l *List) Add(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	if l.NextID < 1 {
		l.NextID = 1
	}
	t := Task{ID: l.NextID, Title: title}
	l.Tasks = append(l.Tasks, t)
	l.NextID++
	return t, nil
}

func (l *List) Complete(id int) error {
	i := l.indexOf(id)
	if i < 0 {
		return fmt.Errorf("complete task %d: %w", id, ErrNotFound)
	}
	l.Tasks[i].Done = true
	return nil
}

func (l *List) Delete(id int) error {
	i := l.indexOf(id)
	if i < 0 {
		return fmt.Errorf("delete task %d: %w", id, ErrNotFound)
	}
	l.Tasks = append(l.Tasks[:i], l.Tasks[i+1:]...)
	return nil
}

func (l *List) Filter(filter string) ([]Task, error) {
	var keep func(Task) bool
	switch filter {
	case FilterAll, "":
		keep = func(Task) bool { return true }
	case FilterPending:
		keep = func(t Task) bool { return !t.Done }
	case FilterDone:
		keep = func(t Task) bool { return t.Done }
	default:
		return nil, fmt.Errorf("%w %q: use all, pending or done", ErrInvalidFilter, filter)
	}

	result := []Task{}
	for _, t := range l.Tasks {
		if keep(t) {
			result = append(result, t)
		}
	}
	return result, nil
}

func (l *List) indexOf(id int) int {
	for i, t := range l.Tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}
