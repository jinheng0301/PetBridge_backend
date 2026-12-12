// Package llm defines the provider-neutral interface the AI gateway builds on,
// plus the translation prompt, output parser and price table. Provider
// implementations live in sub-packages (gemini, claude, fake); no SDK type is
// exposed outside them.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// PromptVersion must be bumped whenever any translation prompt text changes
// (it is part of the translation cache key).
const PromptVersion = "t3"

// PolishPromptVersion must be bumped whenever any polish prompt fragment
// changes (it is part of the polish cache key).
const PolishPromptVersion = "p1"

// TierLight is the only polish tier in the MVP (backend TRD 10.3.4).
const TierLight = "light"

type TranslateRequest struct{ Text, SrcLang, TgtLang string }

type Usage struct{ InputTokens, OutputTokens int64 }

// Result is a provider's answer to a translate or polish call.
type Result struct {
	Text, Risk, Model string
	Usage             Usage
}

// PolishRequest asks for the base translation Text to be re-toned for a
// receiver of type MBTI. Source is the original message, used only to check
// meaning; it is empty when sender and receiver share a language.
type PolishRequest struct{ Text, Source, SrcLang, TgtLang, MBTI, Tier string }

type Provider interface {
	// Name is "gemini" | "claude" | "fake-primary" | "fake-secondary".
	Name() string
	Translate(ctx context.Context, req TranslateRequest) (Result, error)
	Polish(ctx context.Context, req PolishRequest) (Result, error)
}

var (
	ErrRateLimited = errors.New("llm: rate limited")      // HTTP 429
	ErrBadOutput   = errors.New("llm: unparsable output") // not the agreed JSON, or empty text
	ErrOverloaded  = errors.New("llm: overloaded")        // HTTP 503, or Anthropic's 529
)

// HTTPError wraps a provider's failed call by its HTTP status so the gateway
// can tell the cases apart: 429 matches ErrRateLimited, 503 and 529 match
// ErrOverloaded, and 504 matches context.DeadlineExceeded (Gemini answers 504
// when it cannot finish before the deadline the SDK sends it). The provider's
// own message stays in the chain for the logs.
func HTTPError(provider string, status int, err error) error {
	switch status {
	case 429:
		return fmt.Errorf("%s: %w: %w", provider, ErrRateLimited, err)
	case 503, 529:
		return fmt.Errorf("%s: %w: %w", provider, ErrOverloaded, err)
	case 504:
		return fmt.Errorf("%s: %w: %w", provider, context.DeadlineExceeded, err)
	}
	return fmt.Errorf("%s: %w", provider, err)
}

// Risk values.
const (
	RiskNone   = "none"
	RiskReview = "review"
	RiskBlock  = "block"
)

// ParseResult parses {"text","risk"}. A missing or unknown risk becomes "none";
// an empty (after trimming) text returns ErrBadOutput.
func ParseResult(raw string) (text, risk string, err error) {
	var v struct {
		Text string `json:"text"`
		Risk string `json:"risk"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &v); err != nil {
		return "", "", ErrBadOutput
	}
	text = strings.TrimSpace(v.Text)
	if text == "" {
		return "", "", ErrBadOutput
	}
	switch v.Risk {
	case RiskReview, RiskBlock:
		risk = v.Risk
	default:
		risk = RiskNone
	}
	return text, risk, nil
}

// ResultSchema is the JSON schema both providers are asked to follow.
func ResultSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"text": map[string]any{"type": "string"},
			"risk": map[string]any{"type": "string", "enum": []string{RiskNone, RiskReview, RiskBlock}},
		},
		"required":             []string{"text", "risk"},
		"additionalProperties": false,
	}
}
