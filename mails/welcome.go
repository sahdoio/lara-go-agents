package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

type Welcome struct {
	User    models.User
	Message string
}

func (m Welcome) Build() mail.Message {
	return mail.Message{
		Subject: "Welcome to the team, " + m.User.Name,
		View:    "mails.welcome",
		Data:    m,
	}
}
