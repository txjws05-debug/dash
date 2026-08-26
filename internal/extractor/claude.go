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
	anthropicURL     = "https://api.anthropic.com/v1/messages"
	anthropicVersion = "2023-06-01"
	maxTokensPerCall = 8000 // approximate token limit for a single extraction call
	maxRetries       = 3
)

// ClaudeExtractor uses the Anthropic Messages API to extract facts from text.
type ClaudeExtractor struct {
	apiKey  string
	model   string
	client  *http.Client
}

// NewClaudeExtractor creates a new Claude-backed extractor.
// apiKey: Anthropic API key. If empty, reads from ANTHROPIC_API_KEY env var.
// model: Claude model to use (e.g. "claude-sonnet-5"). If empty, defaults to claude-sonnet-5.
func NewClaudeExtractor(apiKey, model string) *ClaudeExtractor {
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if model == "" {
		model = "claude-sonnet-5"
	}
	return &ClaudeExtractor{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

// Extract runs fact extraction on the given text.
func (e *ClaudeExtractor) Extract(ctx context.Context, text string, source string) ([]memory.Memory, error) {
	if e.apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	// Split large text into chunks.
	chunks := splitText(text, maxTokensPerCall)

	var allFacts []memory.Memory
	seen := make(map[string]bool)

	for _, chunk := range chunks {
		facts, err := e.extractChunk(ctx, chunk, source, len(chunks) > 1)
		if err != nil {
			return nil, fmt.Errorf("extract chunk: %w", err)
		}

		// Deduplicate across chunks.
		for _, f := range facts {
			if !seen[f.Key] {
				seen[f.Key] = true
				allFacts = append(allFacts, f)
			}
		}
	}

	return allFacts, nil
}

func (e *ClaudeExtractor) extractChunk(ctx context.Context, text string, source string, isChunk bool) ([]memory.Memory, error) {
	systemPrompt := buildSystemPrompt(source, isChunk)

	messages := []map[string]interface{}{
		{
			"role":    "user",
			"content": text,
		},
	}

	body := map[string]interface{}{
		"model":      e.model,
		"max_tokens": 4096,
		"system":     systemPrompt,
		"messages":   messages,
		"tools": []map[string]interface{}{
			{
				"name":        "extract_facts",
				"description": "提取文本中的结构化事实并保存",
				"input_schema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"facts": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"key": map[string]interface{}{
										"type":        "string",
										"description": "三段式 key: namespace.entity.attribute，例如 alpha.project.language",
									},
									"value": map[string]interface{}{
										"type":        "string",
										"description": "事实的值",
									},
									"type": map[string]interface{}{
										"type":        "string",
										"enum":        []string{"fact", "preference", "entity", "relation"},
										"description": "事实类型: fact=客观事实, preference=偏好, entity=实体名, relation=关系",
									},
									"confidence": map[string]interface{}{
										"type":        "number",
										"description": "置信度 0.0~1.0",
									},
									"source_line": map[string]interface{}{
										"type":        "integer",
										"description": "原文行号（可选），从1开始计数",
									},
								},
								"required": []string{"key", "value", "type", "confidence"},
							},
						},
					},
					"required": []string{"facts"},
				},
			},
		},
	}

	return e.callAPI(ctx, body)
}

func (e *ClaudeExtractor) callAPI(ctx context.Context, body map[string]interface{}) ([]memory.Memory, error) {
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<attempt) * time.Second) // exponential backoff
		}

		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, "POST", anthropicURL, bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", e.apiKey)
		req.Header.Set("anthropic-version", anthropicVersion)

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
			// Don't retry on 4xx errors (except 429).
			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 {
				return nil, lastErr
			}
			continue
		}

		return parseResponse(respBody)
	}

	return nil, fmt.Errorf("after %d retries: %w", maxRetries, lastErr)
}

func buildSystemPrompt(source string, isChunk bool) string {
	var sb strings.Builder
	sb.WriteString("你是一个事实抽取引擎。从给定文本中提取所有结构化事实。\n\n")
	sb.WriteString("规则：\n")
	sb.WriteString("- Key 使用 namespace.entity.attribute 三段式格式，全部小写，用点号分隔\n")
	sb.WriteString("- namespace 从文件名或内容主题推断（如文件名是 design.md 则用 design）\n")
	sb.WriteString("- 每条事实必须标注置信度 (0.0 ~ 1.0)\n")
	sb.WriteString("- 不确定的事实降低置信度，不要编造不存在的信息\n")
	sb.WriteString("- 类型: fact=客观事实, preference=用户偏好, entity=实体名, relation=关系\n")
	sb.WriteString("- 尽量标注来源行号 (从1开始)\n")
	sb.WriteString(fmt.Sprintf("- 所有事实的 source 字段填入: %s\n", source))

	if isChunk {
		sb.WriteString("- 这是文件的一部分，只提取当前片段中的事实\n")
	}

	return sb.String()
}

// splitText splits text into chunks based on approximate token count.
// Uses a simple heuristic: ~4 characters per token.
func splitText(text string, maxTokens int) []string {
	maxChars := maxTokens * 4
	if len(text) <= maxChars {
		return []string{text}
	}

	var chunks []string
	paragraphs := strings.Split(text, "\n\n")

	current := ""
	for _, p := range paragraphs {
		if len(current)+len(p) > maxChars && current != "" {
			chunks = append(chunks, current)
			current = p
		} else {
			if current != "" {
				current += "\n\n"
			}
			current += p
		}
	}
	if current != "" {
		chunks = append(chunks, current)
	}
	return chunks
}

// --- Response parsing ---

type apiResponse struct {
	Content []contentBlock `json:"content"`
	Stop    string         `json:"stop_reason"`
}

type contentBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type extractInput struct {
	Facts []extractFact `json:"facts"`
}

type extractFact struct {
	Key        string  `json:"key"`
	Value      string  `json:"value"`
	Type       string  `json:"type"`
	Confidence float64 `json:"confidence"`
	SourceLine int     `json:"source_line"`
}

func parseResponse(data []byte) ([]memory.Memory, error) {
	var resp apiResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	for _, block := range resp.Content {
		if block.Type == "tool_use" && block.Name == "extract_facts" {
			var input extractInput
			if err := json.Unmarshal(block.Input, &input); err != nil {
				return nil, fmt.Errorf("parse extract_facts input: %w", err)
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
	}

	// If no tool_use found, check for text-only response (model didn't call tool).
	for _, block := range resp.Content {
		if block.Type == "text" && strings.TrimSpace(block.Text) != "" {
			return nil, fmt.Errorf("model returned text instead of tool call: %s", truncate(block.Text, 200))
		}
	}

	return nil, fmt.Errorf("no extract_facts tool call in response (stop: %s)", resp.Stop)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
