package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/chun/mem/internal/memory"
)

const protocolVersion = "2024-11-05"

// Server runs the MCP stdio JSON-RPC loop.
type Server struct {
	store *memory.Store
}

// NewServer creates a new MCP server backed by the given store.
func NewServer(store *memory.Store) *Server {
	return &Server{store: store}
}

// Run starts the stdio read/write loop. It blocks until stdin closes or an
// unrecoverable error occurs.
func (s *Server) Run() error {
	scanner := bufio.NewScanner(os.Stdin)
	// Increase buffer: some MCP clients send large initialize requests.
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			s.writeError(nil, ErrParse, "parse error: "+err.Error())
			continue
		}

		result, rpcErr := s.handleMethod(req.Method, req.Params)
		s.writeResponse(req.ID, result, rpcErr)
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		return fmt.Errorf("stdin scanner: %w", err)
	}
	return nil
}

func (s *Server) handleMethod(method string, params json.RawMessage) (interface{}, *RPCError) {
	switch method {
	case "initialize":
		return s.handleInitialize()
	case "tools/list":
		return s.handleToolsList()
	case "tools/call":
		return s.handleToolsCall(params)
	case "notifications/initialized":
		// No response expected for notifications.
		return nil, nil
	default:
		return nil, &RPCError{Code: ErrMethod, Message: "method not found: " + method}
	}
}

func (s *Server) handleInitialize() (interface{}, *RPCError) {
	return InitializeResult{
		ProtocolVersion: protocolVersion,
		ServerInfo: ServerInfo{
			Name:    "mem",
			Version: "0.1.0",
		},
		Capabilities: Capabilities{
			Tools: &ToolsCapability{ListChanged: false},
		},
	}, nil
}

func (s *Server) handleToolsList() (interface{}, *RPCError) {
	return map[string]interface{}{
		"tools": ToolDefinitions(),
	}, nil
}

func (s *Server) handleToolsCall(params json.RawMessage) (interface{}, *RPCError) {
	var call ToolCallParams
	if err := json.Unmarshal(params, &call); err != nil {
		return nil, &RPCError{Code: ErrParams, Message: "invalid params: " + err.Error()}
	}

	result, err := CallTool(s.store, call.Name, call.Arguments)
	if err != nil {
		return nil, &RPCError{Code: ErrInternal, Message: err.Error()}
	}

	return map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": toJSON(result),
			},
		},
	}, nil
}

func (s *Server) writeResponse(id interface{}, result interface{}, rpcErr *RPCError) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
		Error:   rpcErr,
	}
	s.writeJSON(resp)
}

func (s *Server) writeError(id interface{}, code int, message string) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: message},
	}
	s.writeJSON(resp)
}

func (s *Server) writeJSON(v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mcp: marshal error: %v\n", err)
		return
	}
	fmt.Println(string(b))
}

func toJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
