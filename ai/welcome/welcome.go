// Package welcome is the agent that writes the body of the welcome email.
package welcome

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tmc/langchaingo/llms"

	"app/ai"
	"app/models"
	"app/services"
)

const fallbackMessage = "We're glad to have you on board. Your account is ready, and everything you need is one sign-in away."

// Write asks the LLM for a short greeting and falls back to a fixed text,
// so a missing key or an AI outage never blocks the welcome email...
func Write(ctx context.Context, user models.User) string {
	llm := services.From(ctx).LLM
	if llm == nil {
		return fallbackMessage
	}

	ctx, span := ai.StartAgent(ctx, "welcome")
	defer span.End()

	message, err := ai.Complete(ctx, llm, prompt(user),
		llms.WithMaxTokens(4000),
		llms.WithThinkingEffort(llms.ThinkingEffortLow),
	)
	message = strings.TrimSpace(message)
	if err != nil || message == "" {
		slog.WarnContext(ctx, "Couldn't write a welcome message with the LLM; using the default.", "user", user.ID, "error", err)

		return fallbackMessage
	}

	return message
}

func prompt(user models.User) string {
	return fmt.Sprintf(`Write the body of a short welcome email for a new member of our team's internal app.

The new member's name is %q.

Write two or three warm, professional sentences in English, addressed to them by first name.
Return only the body text: no subject line, no greeting line like "Hi", no signature, no placeholders.`, user.Name)
}
