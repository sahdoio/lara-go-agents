package ai

import (
	"context"
	"log/slog"
	"time"

	"github.com/tmc/langchaingo/llms"
	"go.laravel.com/tracing"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"app/services"
)

// Every AI call is traced and logged with the OpenTelemetry GenAI attribute names
// (gen_ai.*), so tracing tools such as Jaeger, Grafana or Sentry can read them.

type agentKey struct{}

// StartAgent opens the span every LLM call and tool call of one agent run nests under,
// and names the agent in the logs those calls write. Always end the span...
func StartAgent(ctx context.Context, agent string) (context.Context, tracing.Span) {
	llm := services.From(ctx)
	ctx = context.WithValue(ctx, agentKey{}, agent)

	return tracing.Start(ctx, "ai.agent "+agent,
		"gen_ai.operation.name", "invoke_agent",
		"gen_ai.agent.name", agent,
		"gen_ai.provider.name", llm.LLMProvider,
		"gen_ai.request.model", llm.LLMModel,
	)
}

func agentOf(ctx context.Context) string {
	if agent, ok := ctx.Value(agentKey{}).(string); ok {
		return agent
	}

	return "unknown"
}

// Generate calls the model like llm.GenerateContent, recording a span and a log line
// with how long it took, the tokens it used and how many tools it asked for...
func Generate(ctx context.Context, llm llms.Model, messages []llms.MessageContent, options ...llms.CallOption) (*llms.ContentResponse, error) {
	model := services.From(ctx).LLMModel
	ctx, span := tracing.Start(ctx, "ai.llm "+model,
		"gen_ai.operation.name", "chat",
		"gen_ai.agent.name", agentOf(ctx),
		"gen_ai.request.model", model,
		"gen_ai.request.messages", len(messages),
	)
	defer span.End()

	started := time.Now()
	response, err := llm.GenerateContent(ctx, messages, options...)
	elapsed := time.Since(started)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		slog.WarnContext(ctx, "LLM call failed.", "agent", agentOf(ctx), "model", model, "duration_ms", elapsed.Milliseconds(), "error", err)

		return nil, err
	}

	input, output, calls := usage(response)
	span.SetAttributes(
		attribute.Int("gen_ai.usage.input_tokens", input),
		attribute.Int("gen_ai.usage.output_tokens", output),
		attribute.Int("gen_ai.response.tool_calls", calls),
	)
	slog.InfoContext(ctx, "LLM call.",
		"agent", agentOf(ctx), "model", model, "duration_ms", elapsed.Milliseconds(),
		"input_tokens", input, "output_tokens", output, "tool_calls", calls,
	)

	return response, nil
}

// Complete sends one prompt and returns the text answer, traced like [Generate]...
func Complete(ctx context.Context, llm llms.Model, prompt string, options ...llms.CallOption) (string, error) {
	response, err := Generate(ctx, llm, []llms.MessageContent{llms.TextParts(llms.ChatMessageTypeHuman, prompt)}, options...)
	if err != nil {
		return "", err
	}
	if len(response.Choices) == 0 {
		return "", nil
	}

	return response.Choices[0].Content, nil
}

// traceTool wraps one tool call in a span and a log line...
func traceTool(ctx context.Context, name, arguments string, run func(context.Context) (string, bool)) string {
	ctx, span := tracing.Start(ctx, "ai.tool "+name,
		"gen_ai.operation.name", "execute_tool",
		"gen_ai.agent.name", agentOf(ctx),
		"gen_ai.tool.name", name,
		"gen_ai.tool.call.arguments", truncate(arguments, 1000),
	)
	defer span.End()

	started := time.Now()
	result, ok := run(ctx)
	elapsed := time.Since(started)

	span.SetAttributes(attribute.Bool("ai.tool.ok", ok), attribute.String("gen_ai.tool.call.result", truncate(result, 1000)))
	if !ok {
		span.SetStatus(codes.Error, truncate(result, 200))
	}
	slog.InfoContext(ctx, "AI tool call.", "agent", agentOf(ctx), "tool", name, "ok", ok, "duration_ms", elapsed.Milliseconds(), "arguments", truncate(arguments, 300))

	return result
}

// usage reads token counts from either provider's generation info...
func usage(response *llms.ContentResponse) (input, output, calls int) {
	for _, choice := range response.Choices {
		calls += len(choice.ToolCalls)
		input = max(input, count(choice.GenerationInfo, "PromptTokens", "InputTokens"))
		output = max(output, count(choice.GenerationInfo, "CompletionTokens", "OutputTokens"))
	}

	return input, output, calls
}

func count(info map[string]any, keys ...string) int {
	for _, key := range keys {
		switch n := info[key].(type) {
		case int:
			return n
		case int64:
			return int(n)
		case float64:
			return int(n)
		}
	}

	return 0
}

func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}

	return text[:limit] + "…"
}
