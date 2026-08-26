package extractor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chun/mem/internal/memory"
)

const (
	openaiDefaultBaseURL   = "https://api.deepseek.com/v1"
	openaiDefaultModel     = "deepseek-chat"
	openaiMaxTokensPerCall = 8000
	openaiMaxRetries       = 3
)

type OpenAIExtractor struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func NewOpenAIExtractor(apiKey, baseURL, model string) *OpenAIExtractor {
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if baseURL == "" {
		baseURL = os.Getenv("OPENAI_BASE_URL")
		if baseURL == "" {
			baseURL = openaiDefaultBaseURL
		}
	}
	if model == "" {
		model = os.Getenv("OPENAI_MODEL")
		if model == "" {
			model = openaiDefaultModel
		}
	}
	return &OpenAIExtractor{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 120 * time.Second},
	}
}

func (e *OpenAIExtractor) Extract(ctx context.Context, text, source string) ([]memory.Memory, error) {
	if e.apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY not set")
	}
	chunks := splitText(text, openaiMaxTokensPerCall)
	var allFacts []memory.Memory
	seen := make(map[string]bool)
	for _, chunk := range chunks {
		facts, err := e.extractChunk(ctx, chunk, source, len(chunks) > 1)
		if err != nil {
			return nil, fmt.Errorf("extract chunk: %w", err)
		}
		for _, f := range facts {
			if !seen[f.Key] {
				seen[f.Key] = true
				allFacts = append(allFacts, f)
			}
		}
	}
	return allFacts, nil
}

func (e *OpenAIExtractor) extractChunk(ctx context.Context, text, source string, isChunk bool) ([]memory.Memory, error) {
	systemPrompt := buildSystemPrompt(source, isChunk) +
		"\n\n【输出格式】只输出 JSON,不要任何额外文字。结构:" +
		`{"facts":[{"key":"namespace.entity.attribute","value":"...","type":"fact|preference|entity|relation","confidence":0.0,"source_line":1}]}`

	body := map[string]interface{}{
		"model": e.model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": text},
		},
		"response_format": map[string]string{"type": "json_object"},
		"max_tokens":     4096,
		"temperature":    0,
	}
	return e.callAPI(ctx, body)
}

func (e *OpenAIExtractor) callAPI(ctx context.Context, body map[string]interface{}) ([]memory.Memory, error) {
	var lastErr error
	for attempt := 0; attempt < openaiMaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<attempt) * time.Second)
		}
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		url := strings.TrimRight(e.baseURL, "/") + "/chat/completions"
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+e.apiKey)

		resp, err := e.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 {
				return nil, lastErr
			}
			continue
		}
		return parseOpenAIResponse(respBody)
	}
	return nil, fmt.Errorf("after %d retries: %w", openaiMaxRetries, lastErr)
}

type openaiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

func parseOpenAIResponse(data []byte) ([]memory.Memory, error) {
	var resp openaiResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("empty choices")
	}
	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return nil, fmt.Errorf("empty content (finish: %s)", resp.Choices[0].FinishReason)
	}
	// 复用 claude.go 里的 extractInput
	var input extractInput
	if err := json.Unmarshal([]byte(content), &input); err != nil {
		return nil, fmt.Errorf("parse JSON content: %w (raw: %s)", err, truncate(content, 200))
	}
	var memories []memory.Memory
	now := time.Now()
	for _, f := range input.Facts {
		mt := memory.MemoryType(f.Type)
		if mt == "" {
			mt = memory.TypeFact
		}
		memories = append(memories, memory.Memory{
			Key:        f.Key,
			Value:      f.Value,
			Type:       mt,
			Confidence: f.Confidence,
			SourceLine: f.SourceLine,
			CreatedAt:  now,
			UpdatedAt:  now,
		})
	}
	return memories, nil
}