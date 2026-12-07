package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
)

const protocolVersion = "2025-06-18"

type rpcRequest struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method"`
	Params  json.RawMessage  `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Result  any              `json:"result,omitempty"`
	Error   *rpcError        `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (s *Server) ServeJSONRPC(ctx context.Context, reader io.Reader, writer io.Writer) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	encoder := json.NewEncoder(writer)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var request rpcRequest
		if err := json.Unmarshal(line, &request); err != nil {
			if err := encoder.Encode(errorResponse(nil, -32700, "Parse error", err.Error())); err != nil {
				return err
			}
			continue
		}

		response, ok := s.handleRPCRequest(ctx, request)
		if !ok {
			continue
		}
		if err := encoder.Encode(response); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) handleRPCRequest(ctx context.Context, request rpcRequest) (rpcResponse, bool) {
	if request.ID == nil && request.Method == "notifications/initialized" {
		return rpcResponse{}, false
	}
	if request.ID == nil {
		return rpcResponse{}, false
	}

	switch request.Method {
	case "initialize":
		return successResponse(request.ID, map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities": map[string]any{
				"tools":     map[string]any{"listChanged": false},
				"resources": map[string]any{"subscribe": false, "listChanged": false},
			},
			"serverInfo": map[string]any{
				"name":    "zhilu-notes",
				"title":   "Zhilu Notes",
				"version": "0.1.0",
			},
			"instructions": "使用笔记工具搜索、读取并安全编辑本地笔记。",
		}), true
	case "ping":
		return successResponse(request.ID, map[string]any{}), true
	case "tools/list":
		return successResponse(request.ID, map[string]any{"tools": s.ListTools()}), true
	case "tools/call":
		params := map[string]any{}
		if len(request.Params) > 0 {
			if err := json.Unmarshal(request.Params, &params); err != nil {
				return errorResponse(request.ID, -32602, "Invalid params", err.Error()), true
			}
		}
		name, _ := params["name"].(string)
		arguments, _ := params["arguments"].(map[string]any)
		result, err := s.CallTool(ctx, name, arguments)
		if err != nil {
			return toolErrorResponse(request.ID, err), true
		}
		return successResponse(request.ID, result), true
	case "resources/list":
		return successResponse(request.ID, map[string]any{"resources": s.ListResources()}), true
	case "resources/read":
		params := map[string]any{}
		if len(request.Params) > 0 {
			if err := json.Unmarshal(request.Params, &params); err != nil {
				return errorResponse(request.ID, -32602, "Invalid params", err.Error()), true
			}
		}
		uri, _ := params["uri"].(string)
		content, err := s.ReadResource(ctx, uri)
		if err != nil {
			return toolErrorResponse(request.ID, err), true
		}
		return successResponse(request.ID, map[string]any{"contents": []ResourceContent{content}}), true
	default:
		return errorResponse(request.ID, -32601, "Method not found", request.Method), true
	}
}

func successResponse(id *json.RawMessage, result any) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id, Result: result}
}

func errorResponse(id *json.RawMessage, code int, message string, data any) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message, Data: data}}
}

func toolErrorResponse(id *json.RawMessage, err error) rpcResponse {
	var toolErr *ToolError
	if asToolError(err, &toolErr) {
		return errorResponse(id, -32000, toolErr.Message, map[string]any{
			"code": toolErr.Code,
			"data": toolErr.Data,
		})
	}
	return errorResponse(id, -32000, err.Error(), nil)
}

func asToolError(err error, target **ToolError) bool {
	if typed, ok := err.(*ToolError); ok {
		*target = typed
		return true
	}
	return false
}
