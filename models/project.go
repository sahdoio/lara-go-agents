package models

import "time"

type Project struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Tasks      []Task `json:"tasks,omitzero" model:"has_many"`
	TasksCount *int   `json:"tasks_count,omitzero" model:"count"`
}
