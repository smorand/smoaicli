package llamacpp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/smorand/smoaicli/internal/inference"
	"github.com/smorand/smoaicli/internal/logging"
)

// Backend implements the inference.Backend interface using llama.cpp.
type Backend struct {
	server          *Server
	client          *http.Client // For regular requests with timeout
	streamingClient *http.Client // For streaming requests without overall timeout
	cfg             *Config
	logger          *logging.Logger
}

// New creates a new llama.cpp backend.
func New(cfg *Config, logger *logging.Logger) *Backend {
	return &Backend{
		cfg:    cfg,
		logger: logger.WithComponent("llamacpp"),
		// Regular client with timeout for health checks, tokenize, etc.
		client: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
		// Streaming client without overall timeout - relies on context cancellation.
		// The streaming response body can take arbitrarily long to complete.
		streamingClient: &http.Client{},
	}
}

// Start starts the llama.cpp server.
func (b *Backend) Start(ctx context.Context) error {
	b.server = NewServer(b.cfg, b.logger)
	return b.server.Start(ctx)
}

// Stop stops the llama.cpp server.
func (b *Backend) Stop(ctx context.Context) error {
	if b.server == nil {
		return nil
	}
	return b.server.Stop(ctx)
}

// IsReady returns true if the backend is ready.
func (b *Backend) IsReady(_ context.Context) bool {
	return b.server != nil && b.server.IsReady()
}

// Generate performs non-streaming generation.
func (b *Backend) Generate(ctx context.Context, req inference.GenerateRequest, w io.Writer) (*inference.GenerateResponse, error) {
	tokenChan := make(chan string, 100)

	var response *inference.GenerateResponse
	var genErr error

	// Collect tokens
	go func() {
		response, genErr = b.GenerateStream(ctx, req, tokenChan)
	}()

	// Write tokens to writer
	for token := range tokenChan {
		if _, err := w.Write([]byte(token)); err != nil {
			return nil, fmt.Errorf("failed to write token: %w", err)
		}
	}

	return response, genErr
}

// GenerateStream performs streaming generation.
func (b *Backend) GenerateStream(ctx context.Context, req inference.GenerateRequest, tokens chan<- string) (*inference.GenerateResponse, error) {
	defer close(tokens)

	// Build request body
	body := b.buildRequestBody(req)

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	url := fmt.Sprintf("%s/v1/chat/completions", b.server.URL())
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	// Use streaming client (no overall timeout) - relies on context cancellation
	resp, err := b.streamingClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse streaming response
	return b.parseStreamResponse(resp.Body, tokens)
}

// CountTokens returns the token count for the given text.
func (b *Backend) CountTokens(ctx context.Context, text string) (int, error) {
	body := map[string]interface{}{
		"content": text,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/tokenize", b.server.URL())
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := b.client.Do(httpReq)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("server returned %d", resp.StatusCode)
	}

	var result struct {
		Tokens []int `json:"tokens"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	return len(result.Tokens), nil
}

// buildRequestBody builds the request body for chat completions.
func (b *Backend) buildRequestBody(req inference.GenerateRequest) map[string]interface{} {
	messages := make([]map[string]interface{}, 0, len(req.Messages))
	for _, msg := range req.Messages {
		m := map[string]interface{}{
			"role":    string(msg.Role),
			"content": msg.Content,
		}
		if msg.Name != "" {
			m["name"] = msg.Name
		}
		if msg.ToolCallID != "" {
			m["tool_call_id"] = msg.ToolCallID
		}
		if len(msg.ToolCalls) > 0 {
			// Convert to OpenAI format with type: "function" and nested function object
			toolCalls := make([]map[string]interface{}, len(msg.ToolCalls))
			for i, tc := range msg.ToolCalls {
				toolCalls[i] = map[string]interface{}{
					"id":   tc.ID,
					"type": "function",
					"function": map[string]interface{}{
						"name":      tc.Name,
						"arguments": tc.Arguments,
					},
				}
			}
			m["tool_calls"] = toolCalls
		}
		messages = append(messages, m)
	}

	body := map[string]interface{}{
		"messages": messages,
		"stream":   true,
		"stream_options": map[string]interface{}{
			"include_usage": true,
		},
	}

	if req.Temperature > 0 {
		body["temperature"] = req.Temperature
	}
	if req.TopP > 0 {
		body["top_p"] = req.TopP
	}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if len(req.StopSequences) > 0 {
		body["stop"] = req.StopSequences
	}
	if req.RepeatPenalty > 0 {
		body["repeat_penalty"] = req.RepeatPenalty
	}

	// Add tools if present
	if len(req.Tools) > 0 {
		tools := make([]map[string]interface{}, 0, len(req.Tools))
		for _, tool := range req.Tools {
			tools = append(tools, map[string]interface{}{
				"type": "function",
				"function": map[string]interface{}{
					"name":        tool.Name,
					"description": tool.Description,
					"parameters":  tool.Parameters,
				},
			})
		}
		body["tools"] = tools
	}

	return body
}

// parseStreamResponse parses the SSE stream response.
func (b *Backend) parseStreamResponse(r io.Reader, tokens chan<- string) (*inference.GenerateResponse, error) {
	scanner := bufio.NewScanner(r)
	response := &inference.GenerateResponse{}
	var contentBuilder strings.Builder
	// Use index-based tracking for tool calls (OpenAI streaming uses index, not id)
	toolCallsByIndex := make(map[int]*toolCallAccumulator)

	for scanner.Scan() {
		line := scanner.Text()

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		// Parse SSE data
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var chunk chatCompletionChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			b.logger.Warn().Err(err).Str("data", data).Msg("Failed to parse chunk")
			continue
		}

		// Process choices
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				contentBuilder.WriteString(choice.Delta.Content)
				tokens <- choice.Delta.Content
			}

			// Handle tool calls - use index to correlate across chunks
			for _, tc := range choice.Delta.ToolCalls {
				acc, exists := toolCallsByIndex[tc.Index]
				if !exists {
					acc = &toolCallAccumulator{
						Index: tc.Index,
						Call: inference.ToolCall{
							ID:   tc.ID,
							Name: tc.Function.Name,
						},
					}
					toolCallsByIndex[tc.Index] = acc
				}

				// Update ID if provided (usually only in first chunk)
				if tc.ID != "" {
					acc.Call.ID = tc.ID
				}
				// Update name if provided
				if tc.Function.Name != "" {
					acc.Call.Name = tc.Function.Name
				}
				// Accumulate arguments
				if tc.Function.Arguments != "" {
					acc.Call.Arguments += tc.Function.Arguments
				}
			}

			if choice.FinishReason != "" {
				response.FinishReason = choice.FinishReason
			}
		}

		// Update usage if present
		if chunk.Usage.TotalTokens > 0 {
			response.TokensUsed = inference.TokenUsage{
				PromptTokens:     chunk.Usage.PromptTokens,
				CompletionTokens: chunk.Usage.CompletionTokens,
				TotalTokens:      chunk.Usage.TotalTokens,
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading stream: %w", err)
	}

	// Convert map to slice, sorted by index
	toolCalls := make([]inference.ToolCall, 0, len(toolCallsByIndex))
	for i := 0; i < len(toolCallsByIndex); i++ {
		if acc, ok := toolCallsByIndex[i]; ok {
			toolCalls = append(toolCalls, acc.Call)
		}
	}

	response.Content = contentBuilder.String()
	response.ToolCalls = toolCalls

	return response, nil
}

// chatCompletionChunk represents a streaming response chunk.
type chatCompletionChunk struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Role      string `json:"role"`
			Content   string `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"` // Index is used to correlate chunks
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// toolCallAccumulator tracks tool calls being streamed with their index.
type toolCallAccumulator struct {
	Index int
	Call  inference.ToolCall
}

// Ensure Backend implements inference.Backend.
var _ inference.Backend = (*Backend)(nil)
