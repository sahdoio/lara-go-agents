package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
)

type Services struct {
	// LLM is nil when no ANTHROPIC_API_KEY is set, so features fall back to static text...
	LLM llms.Model
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{LLM: newLLM(env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func newLLM(env *config.Env) llms.Model {
	key := env.String("ANTHROPIC_API_KEY", "")
	if key == "" {
		return nil
	}

	llm, err := anthropic.New(
		anthropic.WithToken(key),
		anthropic.WithModel(env.String("AI_MODEL", "claude-opus-5-5")),
	)
	if err != nil {
		return nil
	}

	return llm
}
