package models

import (
	"errors"
	"strings"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func (t *Task) Validate() error {
	if strings.TrimSpace(t.Title) == "" {
		return errors.New("title cannot be empty")
	}
	return nil
}

type TaskUpdate struct {
	Done *bool `json:"done"`
}

func (tu *TaskUpdate) Validate() error {
	if tu.Done == nil {
		return errors.New("done field is required")
	}
	return nil
}
