package mcpsvc

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/config"
)

func setup(t *testing.T) *Server {
	t.Helper()
	cfg := &config.Config{
		DataDir:      t.TempDir(),
		DailyMinutes: 90,
		Retention:    map[string]float64{"math": 0.9},
	}
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a.Now = func() time.Time { return time.Date(2026, 8, 22, 21, 0, 0, 0, time.Local) }
	return &Server{App: a}
}

func rpc(t *testing.T, s *Server, method string, params map[string]any) map[string]any {
	t.Helper()
	p, _ := json.Marshal(params)
	req := rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: method, Params: p}
	resp := s.handle(&req)
	if resp == nil || resp.Error != nil {
		t.Fatalf("%s: resp=%+v", method, resp)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatalf("%s: result not object: %+v", method, resp.Result)
	}
	return result
}

func TestInitializeHandshake(t *testing.T) {
	s := setup(t)
	res := rpc(t, s, "initialize", map[string]any{})
	if res["protocolVersion"] != ProtocolVersion {
		t.Errorf("protocol = %v", res["protocolVersion"])
	}
	info := res["serverInfo"].(map[string]string)
	if info["name"] != "jarvis" {
		t.Errorf("serverInfo = %v", info)
	}
}

func TestToolsListAndCall(t *testing.T) {
	s := setup(t)

	list := rpc(t, s, "tools/list", map[string]any{})
	tools := list["tools"].([]toolDef)
	found := map[string]bool{}
	for _, td := range tools {
		found[td.Name] = true
	}
	for _, want := range []string{"jarvis_briefing", "jarvis_add", "jarvis_capture", "jarvis_remember"} {
		if !found[want] {
			t.Errorf("missing tool %s", want)
		}
	}

	callRes := rpc(t, s, "tools/call", map[string]any{
		"name": "jarvis_add",
		"arguments": map[string]any{
			"type": "redo", "domain": "dsa", "title": "LC 421 Maximum XOR", "minutes": 25,
		},
	})
	content := callRes["content"].([]map[string]string)
	text := content[0]["text"]
	if !strings.Contains(text, "added redo [dsa/") {
		t.Errorf("add tool output: %s", text)
	}

	callRes = rpc(t, s, "tools/call", map[string]any{"name": "jarvis_what_now"})
	content = callRes["content"].([]map[string]string)
	if !strings.Contains(content[0]["text"], "LC 421") {
		t.Errorf("what_now via mcp missing item: %s", content[0]["text"])
	}
}

func TestCaptureAndRememberThroughMCP(t *testing.T) {
	s := setup(t)
	rpc(t, s, "tools/call", map[string]any{
		"name":      "jarvis_capture",
		"arguments": map[string]any{"text": "power-law forgetting curve #fsrs"},
	})
	res := rpc(t, s, "tools/call", map[string]any{
		"name":      "jarvis_remember",
		"arguments": map[string]any{"topic": "forgetting"},
	})
	content := res["content"].([]map[string]string)
	if !strings.Contains(content[0]["text"], "NOTES") || !strings.Contains(content[0]["text"], "power-law") {
		t.Errorf("remember through mcp broken: %s", content[0]["text"])
	}
}

func TestErrorIsReportedNotPanicked(t *testing.T) {
	s := setup(t)
	p, _ := json.Marshal(map[string]any{
		"name":      "jarvis_done",
		"arguments": map[string]any{"query": "nonexistent thing"},
	})
	res, err := s.callTool(p)
	if err != nil {
		t.Fatal("callTool must convert errors to isError results")
	}
	m := res.(map[string]any)
	if m["isError"] != true {
		t.Errorf("expected isError=true, got %+v", m)
	}
}

func TestStdioFramingBothModes(t *testing.T) {
	s := setup(t)
	var out bytes.Buffer

	initMsg := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`
	notificationMsg := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	toolMsg := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"jarvis_pipeline","arguments":{}}}`
	in := strings.NewReader(initMsg + "\n" + notificationMsg + "\n" + toolMsg + "\n")

	if err := Serve(s.App, in, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 responses (notifications silent), got %d:\n%s", len(lines), out.String())
	}
	var initResp map[string]any
	json.Unmarshal([]byte(lines[0]), &initResp)
	if initResp["id"] == nil {
		t.Error("init response missing id")
	}
	var toolResp map[string]any
	json.Unmarshal([]byte(lines[1]), &toolResp)
	if toolResp["id"] == nil {
		t.Error("tool response missing id")
	}
}
