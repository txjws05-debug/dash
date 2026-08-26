package mcp

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/chun/mem/internal/memory"
)

const (
	ToolMemorySearch   = "memory_search"
	ToolMemoryContext  = "memory_context"
	ToolMemoryRemember = "memory_remember"
)

// ToolDefinitions returns the tool schemas for ToolDiscovery.
func ToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        ToolMemorySearch,
			Description: "搜索 Memory 数据库，通过关键词查找相关的结构化记忆。支持限定命名空间。",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "搜索关键词，在 key 和 value 中模糊匹配",
					},
					"namespace": map[string]interface{}{
						"type":        "string",
						"description": "可选，限定搜索的命名空间（如 alpha）",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "返回结果上限，默认 10",
					},
				},
				Required: []string{"query"},
			},
		},
		{
			Name:        ToolMemoryContext,
			Description: "获取指定命名空间下的所有 Memory 作为上下文。返回格式可选自然语言或键值列表。",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"topic": map[string]interface{}{
						"type":        "string",
						"description": "命名空间或 key 前缀，如 alpha.project",
					},
					"format": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"inline", "keyvalue", "full"},
						"description": "返回格式: inline=自然语言段落, keyvalue=键值列表, full=完整结构",
					},
				},
				Required: []string{"topic"},
			},
		},
		{
			Name:        ToolMemoryRemember,
			Description: "手动添加或更新一条 Memory。如果 key 已存在且 value 不同，会记录历史。",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"key": map[string]interface{}{
						"type":        "string",
						"description": "三段式 key: namespace.entity.attribute",
					},
					"value": map[string]interface{}{
						"type":        "string",
						"description": "事实的值",
					},
					"type": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"fact", "preference", "entity", "relation"},
						"description": "类型: fact, preference, entity, relation",
					},
					"source": map[string]interface{}{
						"type":        "string",
						"description": "来源标识，如 manual 或文件路径",
					},
				},
				Required: []string{"key", "value"},
			},
		},
	}
}

// CallTool dispatches a tool call to the appropriate handler.
func CallTool(store *memory.Store, name string, arguments json.RawMessage) (interface{}, error) {
	switch name {
	case ToolMemorySearch:
		return handleMemorySearch(store, arguments)
	case ToolMemoryContext:
		return handleMemoryContext(store, arguments)
	case ToolMemoryRemember:
		return handleMemoryRemember(store, arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// --- handlers ---

type searchArgs struct {
	Query     string `json:"query"`
	Namespace string `json:"namespace"`
	Limit     int    `json:"limit"`
}

func handleMemorySearch(store *memory.Store, raw json.RawMessage) (interface{}, error) {
	var args searchArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if args.Limit <= 0 {
		args.Limit = 10
	}

	memories, err := store.Find(args.Query, args.Namespace, args.Limit)
	if err != nil {
		return nil, err
	}

	type result struct {
		Key        string  `json:"key"`
		Value      string  `json:"value"`
		Source     string  `json:"source,omitempty"`
		Confidence float64 `json:"confidence"`
	}
	results := make([]result, 0, len(memories))
	for _, m := range memories {
		results = append(results, result{
			Key:        m.Key,
			Value:      m.Value,
			Source:     m.Source,
			Confidence: m.Confidence,
		})
	}

	return map[string]interface{}{"results": results}, nil
}

type contextArgs struct {
	Topic  string `json:"topic"`
	Format string `json:"format"`
}

func handleMemoryContext(store *memory.Store, raw json.RawMessage) (interface{}, error) {
	var args contextArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if args.Format == "" {
		args.Format = "inline"
	}

	memories, err := store.List(args.Topic)
	if err != nil {
		return nil, err
	}

	type factResult struct {
		Key        string  `json:"key"`
		Value      string  `json:"value"`
		Confidence float64 `json:"confidence"`
	}

	facts := make([]factResult, 0, len(memories))
	for _, m := range memories {
		facts = append(facts, factResult{
			Key:        m.Key,
			Value:      m.Value,
			Confidence: m.Confidence,
		})
	}

	switch args.Format {
	case "keyvalue":
		return map[string]interface{}{"facts": facts}, nil
	case "full":
		return map[string]interface{}{"facts": memories}, nil
	default: // inline
		context := buildInlineContext(memories)
		return map[string]interface{}{
			"context": context,
			"facts":   facts,
		}, nil
	}
}

func buildInlineContext(memories []memory.Memory) string {
	if len(memories) == 0 {
		return "暂无相关记忆。"
	}

	var sb strings.Builder
	var currentNs string
	for _, m := range memories {
		ns := strings.SplitN(m.Key, ".", 2)[0]
		if ns != currentNs {
			if currentNs != "" {
				sb.WriteString("。")
			}
			sb.WriteString(fmt.Sprintf("关于 %s: ", ns))
			currentNs = ns
		}
		sb.WriteString(fmt.Sprintf("%s=%s, ", keyLast(m.Key), m.Value))
	}
	sb.WriteString("。")
	return sb.String()
}

func keyLast(key string) string {
	parts := strings.Split(key, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return key
}

type rememberArgs struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Type   string `json:"type"`
	Source string `json:"source"`
}

func handleMemoryRemember(store *memory.Store, raw json.RawMessage) (interface{}, error) {
	var args rememberArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, fmt.Errorf("invalid args: %w", err)
	}
	if args.Type == "" {
		args.Type = "fact"
	}
	if args.Source == "" {
		args.Source = "manual"
	}

	m := memory.Memory{
		Key:        args.Key,
		Value:      args.Value,
		Type:       memory.MemoryType(args.Type),
		Source:     args.Source,
		Confidence: 1.0, // manual entries are considered fully reliable
	}

	changed, err := store.Set(m)
	if err != nil {
		return nil, err
	}

	action := "updated"
	if changed {
		action = "created"
	}

	return map[string]interface{}{
		"ok":     true,
		"action": action,
		"key":    args.Key,
	}, nil
}
