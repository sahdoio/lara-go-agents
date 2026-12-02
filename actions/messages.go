package actions

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tmc/langchaingo/llms"

	"app/models"
	"app/services"
)

const defaultWelcomeMessage = "We're glad to have you on board. Your account is ready, and everything you need is one sign-in away."

// WriteWelcomeMessage asks the LLM for a short greeting and falls back to a fixed text,
// so a missing key or an AI outage never blocks the welcome email...
func WriteWelcomeMessage(ctx context.Context, user models.User) string {
	llm := services.From(ctx).LLM
	if llm == nil {
		return defaultWelcomeMessage
	}

	message, err := llms.GenerateFromSinglePrompt(ctx, llm, welcomePrompt(user),
		llms.WithMaxTokens(4000),
		llms.WithThinkingEffort(llms.ThinkingEffortLow),
	)
	message = strings.TrimSpace(message)
	if err != nil || message == "" {
		slog.WarnContext(ctx, "Couldn't write a welcome message with the LLM; using the default.", "user", user.ID, "error", err)

		return defaultWelcomeMessage
	}

	return message
}

func welcomePrompt(user models.User) string {
	return fmt.Sprintf(`Write the body of a short welcome email for a new member of our team's internal app.

The new member's name is %q.

Write two or three warm, professional sentences in English, addressed to them by first name.
Return only the body text: no subject line, no greeting line like "Hi", no signature, no placeholders.`, user.Name)
}
