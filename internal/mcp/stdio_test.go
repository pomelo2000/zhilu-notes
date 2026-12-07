package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"notes/internal/services"
)

func TestServeJSONRPCHandlesInitializeToolsAndResources(t *testing.T) {
	server, container := newTestServer(t)
	notebook, err := container.Notebooks.Create(services.CreateNotebookRequest{Name: "RPC", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	note, err := container.Notes.Create(services.CreateNoteRequest{NotebookID: notebook.ID, Title: "RPC note", Content: "RPC body"})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1.0.0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"notes.get_note","arguments":{"id":` + uintString(note.ID) + `}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"notes://notes/` + uintString(note.ID) + `"}}`,
	}, "\n") + "\n"

	var output bytes.Buffer
	if err := server.ServeJSONRPC(context.Background(), strings.NewReader(input), &output); err != nil {
		t.Fatalf("ServeJSONRPC() error = %v", err)
	}

	responses := decodeResponses(t, output.String())
	if len(responses) != 4 {
		t.Fatalf("len(responses) = %d, want 4: %s", len(responses), output.String())
	}
	if responses[0]["id"].(float64) != 1 {
		t.Fatalf("initialize response id = %#v", responses[0]["id"])
	}
	initResult := responses[0]["result"].(map[string]any)
	if initResult["protocolVersion"] != "2025-06-18" {
		t.Fatalf("protocolVersion = %#v", initResult["protocolVersion"])
	}
	if initResult["instructions"] != "使用笔记工具搜索、读取并安全编辑本地笔记。" {
		t.Fatalf("instructions should be localized, got %#v", initResult["instructions"])
	}
	capabilities := initResult["capabilities"].(map[string]any)
	if capabilities["tools"] == nil || capabilities["resources"] == nil {
		t.Fatalf("missing capabilities: %#v", capabilities)
	}

	toolsResult := responses[1]["result"].(map[string]any)
	if len(toolsResult["tools"].([]any)) == 0 {
		t.Fatalf("tools/list returned no tools")
	}

	callResult := responses[2]["result"].(map[string]any)
	content := callResult["content"].([]any)
	if !strings.Contains(content[0].(map[string]any)["text"].(string), "RPC note") {
		t.Fatalf("tools/call text = %#v", content)
	}

	resourceResult := responses[3]["result"].(map[string]any)
	contents := resourceResult["contents"].([]any)
	if !strings.Contains(contents[0].(map[string]any)["text"].(string), "RPC body") {
		t.Fatalf("resources/read contents = %#v", contents)
	}
}

func decodeResponses(t *testing.T, output string) []map[string]any {
	t.Helper()
	var responses []map[string]any
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(line), &response); err != nil {
			t.Fatalf("invalid JSON-RPC response %q: %v", line, err)
		}
		responses = append(responses, response)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan responses: %v", err)
	}
	return responses
}
