package models

import (
	"time"

	"go.laravel.com/date"
)

type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskInProgress TaskStatus = "in_progress"
	TaskDone       TaskStatus = "done"
)

type Task struct {
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	AssigneeID  *int64     `json:"assignee_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      TaskStatus `json:"status"`
	DueOn       *date.Date `json:"due_on"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Project  *Project `json:"project,omitzero" model:"belongs_to"`
	Assignee *User    `json:"assignee,omitzero" model:"belongs_to,foreign_key=assignee_id"`
}

func (t Task) IsOverdue(today date.Date) bool {
	return t.Status != TaskDone && t.DueOn != nil && t.DueOn.Before(today)
}
