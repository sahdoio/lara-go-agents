package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Project = factory.New(func(fake *factory.Faker) models.Project {
	return models.Project{Name: fake.Unique().Company()}
})

var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title:  fake.Sentence(),
		Status: models.TaskTodo,
	}
}).For("project", Project)

var Conversation = factory.New(func(fake *factory.Faker) models.Conversation {
	return models.Conversation{Title: fake.Sentence()}
}).For("user", User)
