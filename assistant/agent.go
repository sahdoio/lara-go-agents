package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"go.laravel.com/date"

	"app/models"
)

const maxSteps = 10

var ErrNotConfigured = errors.New("assistant: no LLM configured")

type Reply struct {
	Text  string
	Tools []string
}

// Run sends the conversation to the model and executes the tools it asks for,
// feeding the results back until it answers in plain text...
func Run(ctx context.Context, llm llms.Model, user models.User, history []models.Message) (Reply, error) {
	if llm == nil {
		return Reply{}, ErrNotConfigured
	}

	tools := Tools()
	byName := make(map[string]Tool, len(tools))
	definitions := make([]llms.Tool, len(tools))
	for i, t := range tools {
		byName[t.Definition.Function.Name] = t
		definitions[i] = t.Definition
	}

	messages := append([]llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt(ctx, user)),
	}, toMessages(history)...)

	var reply Reply
	for range maxSteps {
		response, err := llm.GenerateContent(ctx, messages, llms.WithTools(definitions), llms.WithMaxTokens(16000))
		if err != nil {
			return Reply{}, fmt.Errorf("assistant: %w", err)
		}

		var parts []llms.ContentPart
		var calls []llms.ToolCall
		var text strings.Builder
		for _, choice := range response.Choices {
			parts = append(parts, choice.Parts...)
			calls = append(calls, choice.ToolCalls...)
			if choice.StopReason == "refusal" {
				reply.Text = "I can't help with that request."
				return reply, nil
			}
			text.WriteString(choice.Content)
		}

		if len(calls) == 0 {
			reply.Text = strings.TrimSpace(text.String())
			return reply, nil
		}

		messages = append(messages, llms.MessageContent{Role: llms.ChatMessageTypeAI, Parts: parts})

		results := llms.MessageContent{Role: llms.ChatMessageTypeTool}
		for _, call := range calls {
			reply.Tools = append(reply.Tools, call.FunctionCall.Name)
			results.Parts = append(results.Parts, llms.ToolCallResponse{
				ToolCallID: call.ID,
				Name:       call.FunctionCall.Name,
				Content:    runTool(ctx, byName, call),
			})
		}
		messages = append(messages, results)
	}

	reply.Text = "I couldn't finish that within the allowed number of steps. Try a narrower request."

	return reply, nil
}

// runTool always returns JSON for the model: the result, or an error it can recover from...
func runTool(ctx context.Context, tools map[string]Tool, call llms.ToolCall) string {
	tool, ok := tools[call.FunctionCall.Name]
	if !ok {
		return encode(map[string]string{"error": "unknown tool " + call.FunctionCall.Name})
	}

	result, err := tool.Run(ctx, call.FunctionCall.Arguments)
	if err != nil {
		if isNotFound(err) {
			return encode(map[string]string{"error": "not found"})
		}

		slog.WarnContext(ctx, "Assistant tool failed.", "tool", call.FunctionCall.Name, "error", err)
		return encode(map[string]string{"error": err.Error()})
	}

	return encode(result)
}

func encode(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return `{"error": "couldn't encode the result"}`
	}

	return string(encoded)
}

func toMessages(history []models.Message) []llms.MessageContent {
	messages := make([]llms.MessageContent, 0, len(history))
	for _, message := range history {
		role := llms.ChatMessageTypeHuman
		if message.Role == models.RoleAssistant {
			role = llms.ChatMessageTypeAI
		}
		messages = append(messages, llms.TextParts(role, message.Content))
	}

	return messages
}

func systemPrompt(ctx context.Context, user models.User) string {
	today := date.Today(ctx)

	return fmt.Sprintf(`You are the task assistant inside a small team app. You help %s (user ID %d, %s) manage projects and tasks.

Today is %s (%s).

Use the tools to read and change data; never invent IDs, people, or tasks. Look up IDs with list_projects and list_users before creating or assigning. Resolve relative dates such as "Friday" or "next week" to YYYY-MM-DD from today's date. If a request is ambiguous, such as two people matching a name, ask instead of guessing.

Answer in the language the user writes in. Keep replies short. After a change, confirm what you did, including task IDs.`,
		user.Name, user.ID, user.Email, today.Format("Monday"), today.String())
}
