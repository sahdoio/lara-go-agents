// Package ai holds what every AI agent shares: the loop that lets the model
// call tools, and the Tool type. Each agent lives in its own subpackage.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tmc/langchaingo/llms"

	"app/models"
)

const maxSteps = 10

var ErrNotConfigured = errors.New("ai: no LLM configured")

type Reply struct {
	Text    string
	Results []models.ToolResult
}

// Run sends the system prompt and the conversation to the model and executes the tools it asks for,
// feeding the results back until it answers in plain text...
func Run(ctx context.Context, llm llms.Model, systemPrompt string, history []models.Message, tools []Tool) (Reply, error) {
	if llm == nil {
		return Reply{}, ErrNotConfigured
	}

	byName := make(map[string]Tool, len(tools))
	definitions := make([]llms.Tool, len(tools))
	for i, t := range tools {
		byName[t.Definition.Function.Name] = t
		definitions[i] = t.Definition
	}

	messages := append([]llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
	}, toLLMMessages(history)...)

	var reply Reply
	for range maxSteps {
		response, err := Generate(ctx, llm, messages, llms.WithTools(definitions), llms.WithMaxTokens(16000))
		if err != nil {
			return Reply{}, fmt.Errorf("ai: %w", err)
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

		// One message per result: LangChainGo's openai client (Ollama, Groq) rejects a tool message with several parts...
		for _, call := range calls {
			content := runTool(ctx, byName, call)
			reply.Results = append(reply.Results, models.ToolResult{
				Name:      call.FunctionCall.Name,
				Arguments: rawJSON(call.FunctionCall.Arguments),
				Result:    json.RawMessage(content),
			})
			messages = append(messages, llms.MessageContent{Role: llms.ChatMessageTypeTool, Parts: []llms.ContentPart{
				llms.ToolCallResponse{ToolCallID: call.ID, Name: call.FunctionCall.Name, Content: content},
			}})
		}
	}

	reply.Text = "I couldn't finish that within the allowed number of steps. Try a narrower request."

	return reply, nil
}

// runTool always returns JSON for the model: the result, or an error it can recover from...
func runTool(ctx context.Context, tools map[string]Tool, call llms.ToolCall) string {
	return traceTool(ctx, call.FunctionCall.Name, call.FunctionCall.Arguments, func(ctx context.Context) (string, bool) {
		tool, ok := tools[call.FunctionCall.Name]
		if !ok {
			return encode(map[string]string{"error": "unknown tool " + call.FunctionCall.Name}), false
		}

		result, err := tool.Run(ctx, call.FunctionCall.Arguments)
		if err != nil {
			if isNotFound(err) {
				return encode(map[string]string{"error": "not found"}), false
			}

			slog.WarnContext(ctx, "AI tool failed.", "agent", agentOf(ctx), "tool", call.FunctionCall.Name, "error", err)
			return encode(map[string]string{"error": err.Error()}), false
		}

		return encode(result), !isFailure(result)
	})
}

// isFailure reports results that tell the model its arguments were wrong...
func isFailure(result any) bool {
	failure, ok := result.(map[string]any)
	if !ok {
		return false
	}
	_, invalid := failure["validation_errors"]

	return invalid
}

func encode(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return `{"error": "couldn't encode the result"}`
	}

	return string(encoded)
}

func toLLMMessages(history []models.Message) []llms.MessageContent {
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

// rawJSON keeps the model's arguments only when they're valid JSON, so storing them never fails...
func rawJSON(text string) json.RawMessage {
	if !json.Valid([]byte(text)) {
		return nil
	}

	return json.RawMessage(text)
}
