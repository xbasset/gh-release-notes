package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type JSONSchemaFormat struct {
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Schema      map[string]any `json:"schema"`
	Strict      bool           `json:"strict"`
	Description string         `json:"description,omitempty"`
}

type Request struct {
	Model           string   `json:"model"`
	Input           []any    `json:"input"`
	Temperature     *float64 `json:"temperature,omitempty"`
	MaxOutputTokens *int     `json:"max_output_tokens,omitempty"`
	Text            *struct {
		Format JSONSchemaFormat `json:"format"`
	} `json:"text,omitempty"`
}

type response struct {
	ID         string `json:"id"`
	OutputText string `json:"output_text"`
	Output     []struct {
		Content []struct {
			Type    string `json:"type"`
			Text    string `json:"text,omitempty"`
			Refusal string `json:"refusal,omitempty"`
		} `json:"content"`
	} `json:"output"`
	Usage Usage `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func NewFromEnv(envVar string) (*Client, error) {
	key := os.Getenv(envVar)
	if key == "" {
		return nil, fmt.Errorf("missing OpenAI API key: set %s", envVar)
	}
	return &Client{
		APIKey:  key,
		BaseURL: "https://api.openai.com/v1",
		HTTPClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}, nil
}

type CallOptions struct {
	Model        string
	Temperature  float64
	MaxTokens    int
	SchemaName   string
	Schema       map[string]any
	SystemPrompt string
	UserPrompt   string
}

func (c *Client) CallJSONSchema(ctx context.Context, opt CallOptions, out any) (Usage, error) {
	if c == nil {
		return Usage{}, errors.New("nil OpenAI client")
	}
	if c.APIKey == "" {
		return Usage{}, errors.New("missing OpenAI API key")
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://api.openai.com/v1"
	}
	hc := c.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 120 * time.Second}
	}

	t := opt.Temperature
	max := opt.MaxTokens
	reqBody := Request{
		Model: opt.Model,
		Input: []any{
			map[string]any{"role": "system", "content": opt.SystemPrompt},
			map[string]any{"role": "user", "content": opt.UserPrompt},
		},
		Temperature:     &t,
		MaxOutputTokens: &max,
		Text: &struct {
			Format JSONSchemaFormat `json:"format"`
		}{
			Format: JSONSchemaFormat{
				Type:   "json_schema",
				Name:   opt.SchemaName,
				Schema: opt.Schema,
				Strict: true,
			},
		},
	}

	b, err := json.Marshal(reqBody)
	if err != nil {
		return Usage{}, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/responses", bytes.NewReader(b))
	if err != nil {
		return Usage{}, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := hc.Do(httpReq)
	if err != nil {
		return Usage{}, fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Usage{}, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Try to decode OpenAI error envelope.
		var er response
		_ = json.Unmarshal(body, &er)
		if er.Error != nil && er.Error.Message != "" {
			return Usage{}, fmt.Errorf("openai http %d: %s", resp.StatusCode, er.Error.Message)
		}
		return Usage{}, fmt.Errorf("openai http %d: %s", resp.StatusCode, string(body))
	}

	var r response
	if err := json.Unmarshal(body, &r); err != nil {
		return Usage{}, fmt.Errorf("decode response: %w", err)
	}
	if r.Error != nil {
		return r.Usage, fmt.Errorf("openai error: %s", r.Error.Message)
	}

	text := strings.TrimSpace(r.OutputText)
	if text == "" {
		// Fallback: find first content.text
		for _, outItem := range r.Output {
			for _, cItem := range outItem.Content {
				if cItem.Type == "refusal" {
					if cItem.Refusal != "" {
						return r.Usage, fmt.Errorf("model refusal: %s", cItem.Refusal)
					}
					return r.Usage, fmt.Errorf("model refusal")
				}
				if cItem.Text != "" {
					text = strings.TrimSpace(cItem.Text)
					break
				}
			}
			if text != "" {
				break
			}
		}
	}
	if text == "" {
		return r.Usage, errors.New("openai returned empty output")
	}

	if err := json.Unmarshal([]byte(text), out); err != nil {
		return r.Usage, fmt.Errorf("parse structured json: %w; raw: %s", err, text)
	}
	return r.Usage, nil
}
