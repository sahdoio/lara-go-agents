package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_02_220824_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_02_225936_add_body_to_notifications_table", Run: addBodyToNotificationsTable},
	{Name: "2026_12_02_230400_create_projects_table", Run: createProjectsTable},
	{Name: "2026_12_02_230406_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_02_230409_create_conversations_table", Run: createConversationsTable},
	{Name: "2026_12_02_235900_add_tool_results_to_messages_table", Run: addToolResultsToMessagesTable},
}
