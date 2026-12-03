package feature_test

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tmc/langchaingo/llms"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/ai/taskassistant"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// scriptedLLM answers each GenerateContent call with the next scripted response
// and records the messages it was sent.
type scriptedLLM struct {
	responses []*llms.ContentResponse
	received  [][]llms.MessageContent
}

func (s *scriptedLLM) GenerateContent(_ context.Context, messages []llms.MessageContent, _ ...llms.CallOption) (*llms.ContentResponse, error) {
	s.received = append(s.received, messages)
	response := s.responses[0]
	s.responses = s.responses[1:]

	return response, nil
}

func (s *scriptedLLM) Call(ctx context.Context, prompt string, options ...llms.CallOption) (string, error) {
	return llms.GenerateFromSinglePrompt(ctx, s, prompt, options...)
}

func toolCall(id, name string, arguments any) *llms.ContentResponse {
	encoded, _ := json.Marshal(arguments)
	call := llms.ToolCall{ID: id, Type: "function", FunctionCall: &llms.FunctionCall{Name: name, Arguments: string(encoded)}}

	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{
		ToolCalls:  []llms.ToolCall{call},
		Parts:      []llms.ContentPart{call},
		StopReason: "tool_use",
	}}}
}

func text(content string) *llms.ContentResponse {
	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{Content: content, StopReason: "end_turn"}}}
}

func TestGuestsCannotChat(t *testing.T) {
	client := tests.New(t)

	client.Get("/conversations").AssertRedirect("/login")
}

func TestUsersCannotSeeOtherUsersConversations(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Conversation)

	client.ActingAs(&user).Get(conversationURL(theirs)).AssertNotFound()
	client.ActingAs(&user).
		Post(conversationURL(theirs)+"/messages", url.Values{"content": {"hi"}}).
		AssertNotFound()
}

func TestTheAssistantRunsToolsAndStoresTheReply(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project, func(p *models.Project) { p.Name = "Infra" })
	llm := &scriptedLLM{responses: []*llms.ContentResponse{
		toolCall("call_1", "create_task", map[string]any{"project": project.ID, "title": "Rotate keys", "due_on": "2026-12-04"}),
		text("Created the task Rotate keys."),
	}}
	services.From(client.Context()).LLM = llm

	response := client.ActingAs(&user).
		Post("/conversations", url.Values{"content": {"Create a task to rotate keys in Infra due Friday"}})
	conversation := latestConversationOf(t, client.Context(), user.ID)
	response.AssertRedirect(conversationURL(conversation))

	task, err := model.Query[models.Task]().Where("title", "=", "Rotate keys").First(client.Context())
	require.NoError(t, err)
	assert.Equal(t, project.ID, task.ProjectID)
	require.NotNil(t, task.DueOn)
	assert.Equal(t, "2026-12-04", task.DueOn.String())

	require.Len(t, llm.received, 2)
	last := llm.received[1][len(llm.received[1])-1]
	assert.Equal(t, llms.ChatMessageTypeTool, last.Role)
	result, ok := last.Parts[0].(llms.ToolCallResponse)
	require.True(t, ok, "the tool result is sent back to the model")
	assert.Contains(t, result.Content, `"Rotate keys"`)

	client.ActingAs(&user).
		Get(conversationURL(conversation)).
		AssertOK().
		AssertInertia("Conversations/Index").
		AssertProp("conversation.title", "Create a task to rotate keys in Infra due Friday").
		AssertProp("conversation.messages.0.role", "user").
		AssertProp("conversation.messages.1.role", "assistant").
		AssertProp("conversation.messages.1.content", "Created the task Rotate keys.").
		AssertProp("conversation.messages.1.tools.0", "create_task").
		AssertProp("conversation.messages.1.tool_results.0.name", "create_task").
		AssertProp("conversation.messages.1.tool_results.0.result.id", task.ID).
		AssertProp("conversation.messages.1.tool_results.0.result.title", "Rotate keys")
}

func TestFollowUpMessagesSendTheWholeConversation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	llm := &scriptedLLM{responses: []*llms.ContentResponse{text("Hi!"), text("Still here.")}}
	services.From(client.Context()).LLM = llm

	client.ActingAs(&user).Post("/conversations", url.Values{"content": {"Hello"}})
	conversation := latestConversationOf(t, client.Context(), user.ID)
	client.ActingAs(&user).
		Post(conversationURL(conversation)+"/messages", url.Values{"content": {"Are you there?"}}).
		AssertRedirect(conversationURL(conversation))

	// system prompt + Hello + Hi! + Are you there?
	require.Len(t, llm.received, 2)
	assert.Len(t, llm.received[1], 4)
}

func TestTheAssistantExplainsWhenItIsNotConfigured(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/conversations", url.Values{"content": {"Hello"}})

	client.ActingAs(&user).
		Get(conversationURL(latestConversationOf(t, client.Context(), user.ID))).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("conversation.messages", 2)
		}).
		AssertProp("conversation.messages.1.content",
			"The assistant isn't configured yet: set AI_PROVIDER in .env (ollama, groq or anthropic) and restart the app.")
}

func TestEmptyMessagesAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/conversations", url.Values{"content": {""}}).
		AssertInvalid("content")
}

func TestToolsReturnValidationErrorsToTheModel(t *testing.T) {
	client := tests.New(t)

	result, err := runAssistantTool(t, client.Context(), "create_task", `{"project": 999, "title": ""}`)
	require.NoError(t, err)

	encoded, err := json.Marshal(result)
	require.NoError(t, err)
	assert.Contains(t, string(encoded), "validation_errors")
	assert.Contains(t, string(encoded), `"project"`)
	assert.Contains(t, string(encoded), "title")
}

func TestTheListUsersToolSearchesByNameOrEmail(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Name = "Grace Hopper" })
	client.Create(factories.User, func(u *models.User) { u.Name = "Alan Turing" })

	result, err := runAssistantTool(t, client.Context(), "list_users", `{"search": "grace"}`)
	require.NoError(t, err)

	users, ok := result.([]models.User)
	require.True(t, ok, "list_users returns users")
	require.Len(t, users, 1)
	assert.Equal(t, "Grace Hopper", users[0].Name)
}

func runAssistantTool(t *testing.T, ctx context.Context, name, arguments string) (any, error) {
	t.Helper()

	for _, tool := range taskassistant.Tools(models.User{ID: 1, Name: "Test User"}) {
		if tool.Definition.Function.Name == name {
			return tool.Run(ctx, arguments)
		}
	}
	require.Failf(t, "unknown tool", "no tool named %s", name)

	return nil, nil
}

func latestConversationOf(t *testing.T, ctx context.Context, userID int64) models.Conversation {
	t.Helper()

	conversation, err := model.Query[models.Conversation]().Where("user_id", "=", userID).OrderByDesc("id").First(ctx)
	require.NoError(t, err)

	return conversation
}

func conversationURL(conversation models.Conversation) string {
	return "/conversations/" + strconv.FormatInt(conversation.ID, 10)
}

func TestToolsAcceptNumbersSentAsStringsAndRunSideBySide(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project, func(p *models.Project) { p.Name = "Infra" })
	listing := toolCall("call_1", "list_projects", map[string]any{})
	creating := toolCall("call_2", "create_task", map[string]any{"project": strconv.FormatInt(project.ID, 10), "title": "Rotate keys"})
	listing.Choices[0].ToolCalls = append(listing.Choices[0].ToolCalls, creating.Choices[0].ToolCalls...)
	listing.Choices[0].Parts = append(listing.Choices[0].Parts, creating.Choices[0].Parts...)
	llm := &scriptedLLM{responses: []*llms.ContentResponse{listing, text("Done.")}}
	services.From(client.Context()).LLM = llm

	client.ActingAs(&user).Post("/conversations", url.Values{"content": {"Create Rotate keys in Infra"}})

	task, err := model.Query[models.Task]().Where("title", "=", "Rotate keys").First(client.Context())
	require.NoError(t, err)
	assert.Equal(t, project.ID, task.ProjectID)

	sent := llm.received[1]
	require.GreaterOrEqual(t, len(sent), 2)
	for _, message := range sent[len(sent)-2:] {
		assert.Equal(t, llms.ChatMessageTypeTool, message.Role)
		assert.Len(t, message.Parts, 1, "each tool result goes in its own message")
	}
}

func TestToolsIgnoreAllInOptionalFilters(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	client.CreateMany(2, factories.Task.For("project", project))

	result, err := runAssistantTool(t, client.Context(), "list_tasks", `{"project": "all", "assignee": "", "status": "any"}`)
	require.NoError(t, err)
	tasks, ok := result.([]models.Task)
	require.True(t, ok, "list_tasks returns tasks, got %#v", result)
	assert.Len(t, tasks, 2)
}

func TestToolsResolveNamesSentInPlaceOfIDs(t *testing.T) {
	client := tests.New(t)
	grace := client.Create(factories.User, func(u *models.User) { u.Name = "Grace Hopper" })
	infra := client.Create(factories.Project, func(p *models.Project) { p.Name = "Infra" })
	client.Create(factories.Project, func(p *models.Project) { p.Name = "Infrastructure Docs" })

	result, err := runAssistantTool(t, client.Context(), "create_task", `{"project": "infra", "title": "Rotate keys", "assignee": "grace"}`)
	require.NoError(t, err)
	task, ok := result.(models.Task)
	require.True(t, ok, "create_task returns the task, got %#v", result)
	assert.Equal(t, infra.ID, task.ProjectID, "an exact name wins over partial matches")
	require.NotNil(t, task.AssigneeID)
	assert.Equal(t, grace.ID, *task.AssigneeID)
}

func TestToolsExplainNamesTheyCantResolve(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Project, func(p *models.Project) { p.Name = "Website" })
	client.Create(factories.Project, func(p *models.Project) { p.Name = "Web App" })

	result, err := runAssistantTool(t, client.Context(), "list_tasks", `{"project": "web"}`)
	require.NoError(t, err)
	encoded, _ := json.Marshal(result)
	assert.Contains(t, string(encoded), "validation_errors")
	assert.Contains(t, string(encoded), "ask the user which one")

	result, err = runAssistantTool(t, client.Context(), "list_tasks", `{"project": "Mobile"}`)
	require.NoError(t, err)
	encoded, _ = json.Marshal(result)
	assert.Contains(t, string(encoded), `nothing named \"Mobile\" was found`)
}

func TestToolsUnderstandMeAndTaskTitles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project)
	task := client.Create(factories.Task.For("project", project), func(task *models.Task) { task.Title = "Rotate keys" })

	for _, tool := range taskassistant.Tools(user) {
		if tool.Definition.Function.Name == "assign_task" {
			_, err := tool.Run(client.Context(), `{"task": "rotate keys", "assignee": "me"}`)
			require.NoError(t, err)
		}
	}

	assigned, err := model.Find[models.Task](client.Context(), task.ID)
	require.NoError(t, err)
	require.NotNil(t, assigned.AssigneeID)
	assert.Equal(t, user.ID, *assigned.AssigneeID, "me is the user the tools were built for")
}
