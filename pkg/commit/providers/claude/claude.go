package claude

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

const ProviderName = "claude"

const (
	defaultModel     = "claude-haiku-5-5"
	defaultMaxTokens = 4096
	defaultTimeout   = 10 * time.Second
)

type Claude struct {
	name    string
	apiKey  string
	model   string
	client  *anthropic.Client
	timeout time.Duration
}

// NewClaude creates a provider for the given model. An empty model selects
// ANTHROPIC_MODEL or the built-in default.
func NewClaude(model string) *Claude {
	name := ProviderName
	if model == "" {
		model = os.Getenv("ANTHROPIC_MODEL")
	} else {
		name += ":" + model
	}
	return &Claude{
		name:    name,
		apiKey:  os.Getenv("ANTHROPIC_API_KEY"),
		model:   model,
		timeout: defaultTimeout,
	}
}

// Name returns the provider name, followed by the model when one was requested
// explicitly, so that several models of one provider stay distinct.
func (p *Claude) Name() string {
	return p.name
}

func (p *Claude) IsAvailable() bool {
	return p.apiKey != ""
}

func (p *Claude) SetTimeout(timeout time.Duration) {
	if timeout > 0 {
		p.timeout = timeout
	}
}

func (p *Claude) IsLocal() bool { return false }

func (p *Claude) Ask(ctx context.Context, prompt string) ([]string, error) {
	if !p.IsAvailable() {
		return nil, fmt.Errorf("api key not found")
	}

	if p.client == nil {
		httpClient := &http.Client{
			Timeout: p.timeout,
		}
		client := anthropic.NewClient(
			option.WithAPIKey(p.apiKey),
			option.WithHTTPClient(httpClient),
		)
		p.client = &client
	}

	model := defaultModel
	if len(p.model) > 0 {
		model = p.model
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: int64(defaultMaxTokens),
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	}
	if model == defaultModel {
		// Keep adaptive thinking small enough for the commit-message budget.
		params.OutputConfig.Effort = anthropic.OutputConfigEffortLow
	}
	message, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// "end_turn", "max_tokens", "stop_sequence", "tool_use", "pause_turn", "refusal"
	if len(message.StopReason) != 0 && !validStopReason(message.StopReason) {
		return nil, fmt.Errorf("stopped with reason: %s", message.StopReason)
	}

	if len(message.Content) == 0 {
		return nil, fmt.Errorf("no text content received")
	}

	var text strings.Builder
	for _, content := range message.Content {
		if content.Type == "text" {
			textBlock := content.AsText()
			text.WriteString(textBlock.Text)
		}
	}

	return []string{text.String()}, nil
}

func validStopReason(reason anthropic.StopReason) bool {
	switch reason {
	case anthropic.StopReasonEndTurn:
		return true
	default:
		return false
	}
}
