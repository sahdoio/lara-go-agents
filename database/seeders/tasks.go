package seeders

import (
	"context"

	"go.laravel.com/date"

	"app/actions"
)

func tasks(ctx context.Context) error {
	today := date.Today(ctx)

	projects := []struct {
		name  string
		about string
		tasks []actions.NewTask
	}{
		{"Website", "The public marketing site.", []actions.NewTask{
			{Title: "Redesign the pricing page", DueOn: new(today.AddDays(5))},
			{Title: "Fix broken links in the footer", DueOn: new(today.AddDays(-2))},
			{Title: "Write the launch blog post"},
		}},
		{"Infra", "Servers, deploys, and monitoring.", []actions.NewTask{
			{Title: "Upgrade Postgres to 17", DueOn: new(today.AddDays(10))},
			{Title: "Set up uptime alerts on /up", DueOn: new(today.AddDays(-1))},
		}},
	}

	for _, p := range projects {
		project, err := actions.CreateProject(ctx, p.name, &p.about)
		if err != nil {
			return err
		}

		for _, task := range p.tasks {
			task.ProjectID = project.ID
			if _, err := actions.CreateTask(ctx, task); err != nil {
				return err
			}
		}
	}

	return nil
}
