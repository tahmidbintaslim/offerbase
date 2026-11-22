package server

import (
	"cmp"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/ai"
)

// ConfigFromEnv reads the OFFERBASE_* settings shared by the server binary and the Vercel function.
// Web is left nil; callers that serve the UI set it.
func ConfigFromEnv(pool *pgxpool.Pool) (Config, error) {
	var parties []string
	if v := os.Getenv("OFFERBASE_CLERK_AUTHORIZED_PARTIES"); v != "" {
		parties = strings.Split(v, ",")
	}
	limit := 20
	if v := os.Getenv("OFFERBASE_AI_DAILY_LIMIT"); v != "" {
		var err error
		if limit, err = strconv.Atoi(v); err != nil || limit < 0 {
			return Config{}, errors.New("OFFERBASE_AI_DAILY_LIMIT must be a non-negative integer")
		}
	}
	return Config{
		Pool:                   pool,
		AllowSignup:            os.Getenv("OFFERBASE_ALLOW_SIGNUP") == "true",
		SecureCookies:          os.Getenv("OFFERBASE_SECURE_COOKIES") == "true",
		ClerkPublishableKey:    os.Getenv("OFFERBASE_CLERK_PUBLISHABLE_KEY"),
		ClerkAuthorizedParties: parties,
		AI: ai.Config{
			CFAccountID:        os.Getenv("OFFERBASE_CF_ACCOUNT_ID"),
			CFToken:            os.Getenv("OFFERBASE_CF_AI_TOKEN"),
			BuiltinModel:       os.Getenv("OFFERBASE_AI_BUILTIN_MODEL"),
			GeminiKey:          cmp.Or(os.Getenv("OFFERBASE_GEMINI_API_KEY"), os.Getenv("GEMINI_API_KEY")),
			GeminiModel:        os.Getenv("OFFERBASE_GEMINI_MODEL"),
			DailyLimit:         limit,
			AllowCustomBaseURL: os.Getenv("OFFERBASE_AI_ALLOW_CUSTOM_BASE_URL") == "true",
		},
	}, nil
}
