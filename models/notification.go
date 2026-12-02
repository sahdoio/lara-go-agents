package models

import "time"

type NotificationType string

const (
	NotificationWelcome      NotificationType = "welcome"
	NotificationTaskAssigned NotificationType = "task_assigned"
)

type NotificationChannel string

const (
	ChannelMail NotificationChannel = "mail"
)

type NotificationStatus string

const (
	NotificationPending NotificationStatus = "pending"
	NotificationSent    NotificationStatus = "sent"
	NotificationFailed  NotificationStatus = "failed"
)

type Notification struct {
	ID        int64               `json:"id"`
	UserID    int64               `json:"user_id"`
	Type      NotificationType    `json:"type"`
	Channel   NotificationChannel `json:"channel"`
	Status    NotificationStatus  `json:"status"`
	Body      *string             `json:"body"`
	Error     *string             `json:"error"`
	SentAt    *time.Time          `json:"sent_at"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
