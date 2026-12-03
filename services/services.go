package services

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
	"github.com/tmc/langchaingo/llms/openai"
)

type Services struct {
	// LLM is nil when AI_PROVIDER is empty or "none", so features fall back to static text...
	LLM llms.Model

	// LLMProvider and LLMModel say which model LLM talks to, for traces and logs.
	LLMProvider string
	LLMModel    string
}

func New(env *config.Env, app *laravel.App) Services {
	llm, provider, model := newLLM(env)

	return Services{LLM: llm, LLMProvider: provider, LLMModel: model}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// newLLM picks the model from AI_PROVIDER:
//
//   - ollama: Llama running locally with Ollama, free (default model llama3.1)
//   - groq: Llama hosted by Groq, free tier with an API key (default model llama-3.3-70b-versatile)
//   - anthropic: Claude (default model claude-opus-5-5)
//
// Ollama and Groq are reached through their OpenAI-compatible API, because
// LangChainGo's openai client sends tool definitions and its ollama client doesn't.
func newLLM(env *config.Env) (llms.Model, string, string) {
	provider := env.String("AI_PROVIDER", "none")
	key := env.String("AI_API_KEY", "")

	var llm llms.Model
	var model string
	var err error
	switch provider {
	case "", "none":
		return nil, "", ""
	case "ollama":
		model = setting(env, "AI_MODEL", "llama3.1")
		llm, err = openai.New(
			openai.WithBaseURL(setting(env, "AI_BASE_URL", "http://localhost:11434/v1")),
			openai.WithToken("ollama"), // Ollama ignores it, but the client requires one
			openai.WithModel(model),
		)
	case "groq":
		if key == "" {
			return nil, "", ""
		}
		model = setting(env, "AI_MODEL", "llama-3.3-70b-versatile")
		llm, err = openai.New(
			openai.WithBaseURL(setting(env, "AI_BASE_URL", "https://api.groq.com/openai/v1")),
			openai.WithToken(key),
			openai.WithModel(model),
		)
	case "anthropic":
		if key == "" {
			return nil, "", ""
		}
		model = setting(env, "AI_MODEL", "claude-opus-5-5")
		llm, err = anthropic.New(
			anthropic.WithToken(key),
			anthropic.WithModel(model),
		)
	default:
		slog.Warn("Unknown AI_PROVIDER; AI features are off.", "provider", provider)
		return nil, "", ""
	}

	if err != nil {
		slog.Warn("Couldn't create the LLM client; AI features are off.", "provider", provider, "error", err)
		return nil, "", ""
	}

	return llm, provider, model
}

// setting reads key, using fallback when it's missing or left empty in .env.
func setting(env *config.Env, key, fallback string) string {
	if value := env.String(key, ""); value != "" {
		return value
	}

	return fallback
}
