package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const ProtocolVersion = "2024-11-05"

// --- JSON-RPC 2.0 types ---

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any         `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// --- MCP message types ---

type InitializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
}

type InitializeResult struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    ServerCapabilities `json:"capabilities"`
	ServerInfo      ServerInfo         `json:"serverInfo"`
}

type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ServerCapabilities struct {
	Tools     *CapabilityObj `json:"tools,omitempty"`
	Resources *CapabilityObj `json:"resources,omitempty"`
	Prompts   *CapabilityObj `json:"prompts,omitempty"`
}

type CapabilityObj struct{}

type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	InputSchema InputSchema `json:"inputSchema"`
}

type InputSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]PropertySchema `json:"properties,omitempty"`
	Required   []string                  `json:"required,omitempty"`
}

type PropertySchema struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

type ToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

type ToolCallResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ResourceInfo struct {
	URI      string `json:"uri"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType,omitempty"`
}

type ResourceReadParams struct {
	URI string `json:"uri"`
}

type ResourceContent struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text"`
}

type ResourceReadResult struct {
	Contents []ResourceContent `json:"contents"`
}

type PromptInfo struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required"`
}

type PromptGetParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

type PromptMessage struct {
	Role    string         `json:"role"`
	Content PromptContent  `json:"content"`
}

type PromptContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type PromptGetResult struct {
	Messages []PromptMessage `json:"messages"`
}

// --- Handler signatures ---

type ToolHandler func(arguments map[string]any) (string, error)
type ResourceHandler func(uri string) (string, error)
type PromptHandler func(arguments map[string]any) ([]PromptMessage, error)

// --- Server ---

type toolEntry struct {
	info    ToolInfo
	handler ToolHandler
}

type resourceEntry struct {
	info    ResourceInfo
	handler ResourceHandler
}

type promptEntry struct {
	info    PromptInfo
	handler PromptHandler
}

type Server struct {
	name      string
	version   string
	tools     []toolEntry
	resources []resourceEntry
	prompts   []promptEntry
}

func NewServer(name, version string) *Server {
	return &Server{
		name:    name,
		version: version,
	}
}

func (s *Server) RegisterTool(info ToolInfo, handler ToolHandler) {
	s.tools = append(s.tools, toolEntry{info: info, handler: handler})
}

func (s *Server) RegisterResource(info ResourceInfo, handler ResourceHandler) {
	s.resources = append(s.resources, resourceEntry{info: info, handler: handler})
}

func (s *Server) RegisterPrompt(info PromptInfo, handler PromptHandler) {
	s.prompts = append(s.prompts, promptEntry{info: info, handler: handler})
}

func (s *Server) Serve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	encoder := json.NewEncoder(w)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			resp := Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32700, Message: "Parse error"},
			}
			encoder.Encode(resp)
			continue
		}

		// Notifications have no ID — don't send a response
		if req.ID == nil {
			s.handleNotification(req)
			continue
		}

		result, rpcErr := s.dispatch(req)
		resp := Response{
			JSONRPC: "2.0",
			ID:      req.ID,
		}
		if rpcErr != nil {
			resp.Error = rpcErr
		} else {
			resp.Result = result
		}
		if err := encoder.Encode(resp); err != nil {
			fmt.Fprintf(os.Stderr, "mcp: write error: %v\n", err)
		}
	}

	return scanner.Err()
}

func (s *Server) handleNotification(req Request) {
	// "initialized" and other notifications — no response needed
}

func (s *Server) dispatch(req Request) (any, *RPCError) {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "ping":
		return s.handlePing()
	case "tools/list":
		return s.handleToolsList()
	case "tools/call":
		return s.handleToolsCall(req)
	case "resources/list":
		return s.handleResourcesList()
	case "resources/read":
		return s.handleResourcesRead(req)
	case "prompts/list":
		return s.handlePromptsList()
	case "prompts/get":
		return s.handlePromptsGet(req)
	default:
		return nil, &RPCError{Code: -32601, Message: "Method not found: " + req.Method}
	}
}

func (s *Server) handleInitialize(req Request) (any, *RPCError) {
	caps := ServerCapabilities{}
	if len(s.tools) > 0 {
		caps.Tools = &CapabilityObj{}
	}
	if len(s.resources) > 0 {
		caps.Resources = &CapabilityObj{}
	}
	if len(s.prompts) > 0 {
		caps.Prompts = &CapabilityObj{}
	}

	return InitializeResult{
		ProtocolVersion: ProtocolVersion,
		Capabilities:    caps,
		ServerInfo:      ServerInfo{Name: s.name, Version: s.version},
	}, nil
}

func (s *Server) handlePing() (any, *RPCError) {
	return struct{}{}, nil
}

func (s *Server) handleToolsList() (any, *RPCError) {
	tools := make([]ToolInfo, len(s.tools))
	for i, t := range s.tools {
		tools[i] = t.info
	}
	return map[string]any{"tools": tools}, nil
}

func (s *Server) handleToolsCall(req Request) (any, *RPCError) {
	var params ToolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil, &RPCError{Code: -32602, Message: "Invalid params: " + err.Error()}
	}

	for _, t := range s.tools {
		if t.info.Name == params.Name {
			result, err := t.handler(params.Arguments)
			if err != nil {
				return ToolCallResult{
					Content: []ContentBlock{{Type: "text", Text: err.Error()}},
					IsError: true,
				}, nil
			}
			return ToolCallResult{
				Content: []ContentBlock{{Type: "text", Text: result}},
			}, nil
		}
	}

	return nil, &RPCError{Code: -32602, Message: "Unknown tool: " + params.Name}
}

func (s *Server) handleResourcesList() (any, *RPCError) {
	resources := make([]ResourceInfo, len(s.resources))
	for i, r := range s.resources {
		resources[i] = r.info
	}
	return map[string]any{"resources": resources}, nil
}

func (s *Server) handleResourcesRead(req Request) (any, *RPCError) {
	var params ResourceReadParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil, &RPCError{Code: -32602, Message: "Invalid params: " + err.Error()}
	}

	for _, r := range s.resources {
		if r.info.URI == params.URI {
			text, err := r.handler(params.URI)
			if err != nil {
				return nil, &RPCError{Code: -32603, Message: err.Error()}
			}
			return ResourceReadResult{
				Contents: []ResourceContent{{
					URI:      params.URI,
					MimeType: r.info.MimeType,
					Text:     text,
				}},
			}, nil
		}
	}

	return nil, &RPCError{Code: -32602, Message: "Unknown resource: " + params.URI}
}

func (s *Server) handlePromptsList() (any, *RPCError) {
	prompts := make([]PromptInfo, len(s.prompts))
	for i, p := range s.prompts {
		prompts[i] = p.info
	}
	return map[string]any{"prompts": prompts}, nil
}

func (s *Server) handlePromptsGet(req Request) (any, *RPCError) {
	var params PromptGetParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil, &RPCError{Code: -32602, Message: "Invalid params: " + err.Error()}
	}

	for _, p := range s.prompts {
		if p.info.Name == params.Name {
			messages, err := p.handler(params.Arguments)
			if err != nil {
				return nil, &RPCError{Code: -32603, Message: err.Error()}
			}
			return PromptGetResult{Messages: messages}, nil
		}
	}

	return nil, &RPCError{Code: -32602, Message: "Unknown prompt: " + params.Name}
}
