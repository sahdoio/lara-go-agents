package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

type TaskAssigned struct {
	User    models.User
	Message string
}

func (m TaskAssigned) Build() mail.Message {
	return mail.Message{
		Subject: "You have a new task",
		View:    "mails.task-assigned",
		Data:    m,
	}
}
