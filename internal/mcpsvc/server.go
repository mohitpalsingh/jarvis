package mcpsvc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/mohitpalsingh/jarvis/internal/app"
)

const ProtocolVersion = "2024-11-05"

type Server struct {
	App *app.App
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func Serve(a *app.App, in io.Reader, out io.Writer) error {
	s := &Server{App: a}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1024*1024), 8*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "Content-Length:") {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeErr(out, nil, -32700, "parse error")
			continue
		}
		resp := s.handle(&req)
		if resp != nil {
			b, _ := json.Marshal(resp)
			fmt.Fprintf(out, "%s\n", b)
		}
	}
	return sc.Err()
}

func writeErr(out io.Writer, id json.RawMessage, code int, msg string) {
	b, _ := json.Marshal(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}})
	fmt.Fprintln(out, string(b))
}

func (s *Server) handle(req *rpcRequest) *rpcResponse {
	isNotification := len(req.ID) == 0
	result, err := s.dispatch(req.Method, req.Params)
	if isNotification {
		return nil
	}
	if err != nil {
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32000, Message: err.Error()}}
	}
	return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result}
}

func (s *Server) dispatch(method string, params json.RawMessage) (any, error) {
	switch method {
	case "initialize":
		return map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities": map[string]any{
				"tools":     map[string]any{},
				"resources": map[string]any{"subscribe": false},
				"prompts":   map[string]any{},
			},
			"serverInfo": map[string]string{"name": "jarvis", "version": "1.0.0"},
		}, nil
	case "resources/list":
		return map[string]any{"resources": s.resources()}, nil
	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		json.Unmarshal(params, &p)
		text, err := s.readResource(p.URI)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"contents": []map[string]string{{"uri": p.URI, "mimeType": "text/plain", "text": text}},
		}, nil
	case "prompts/list":
		return map[string]any{"prompts": s.prompts()}, nil
	case "prompts/get":
		var p struct {
			Name      string            `json:"name"`
			Arguments map[string]string `json:"arguments,omitempty"`
		}
		json.Unmarshal(params, &p)
		msgs, err := s.getPrompt(p.Name, p.Arguments)
		if err != nil {
			return nil, err
		}
		return map[string]any{"description": p.Name, "messages": msgs}, nil
	case "notifications/initialized":
		return nil, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": s.tools()}, nil
	case "tools/call":
		return s.callTool(params)
	}
	return nil, fmt.Errorf("unknown method %q", method)
}

type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

func (s *Server) callTool(params json.RawMessage) (any, error) {
	var cp callParams
	if err := json.Unmarshal(params, &cp); err != nil {
		return nil, fmt.Errorf("bad params: %w", err)
	}
	var args map[string]any
	if len(cp.Arguments) > 0 {
		json.Unmarshal(cp.Arguments, &args)
	}

	var sb strings.Builder
	var err error

	switch cp.Name {
	case "jarvis_briefing":
		s.App.Briefing(&sb)
	case "jarvis_what_now":
		s.App.WhatNow(&sb)
	case "jarvis_add":
		err = s.App.Add(assembleSpec(args), &sb)
	case "jarvis_done":
		q, _ := args["query"].(string)
		err = s.App.Done(q, &sb)
	case "jarvis_grade":
		id, _ := args["item"].(string)
		g, _ := args["grade"].(string)
		err = s.App.Grade(id, g, &sb)
	case "jarvis_capture":
		text, _ := args["text"].(string)
		err = s.App.Note(text, &sb)
	case "jarvis_search":
		q, _ := args["query"].(string)
		err = s.App.Find(q, &sb)
	case "jarvis_remember":
		topic, _ := args["topic"].(string)
		err = s.App.Remember(topic, &sb)
	case "jarvis_inbox_promote":
		lineVal, ok := args["line"]
		if !ok {
			return nil, fmt.Errorf("jarvis_inbox_promote requires 'line' argument")
		}
		line, _ := lineVal.(float64)
		domain, _ := args["domain"].(string)
		err = s.App.Promote(fmt.Sprintf("%d %s", int(line), domain), &sb)
	case "jarvis_pipeline":
		s.App.Hunt(&sb)
	case "jarvis_index":
		raw := strings.Fields(fmt.Sprint(args["dirs"]))
		if len(raw) == 0 {
			err = fmt.Errorf("dirs required (space-separated)")
		} else {
			err = s.App.Index(raw, &sb)
		}
	case "jarvis_context_pack":
		var sb, funnelB, sprintB strings.Builder
		s.App.Briefing(&sb)
		if err := s.App.FunnelAnalytics(&funnelB); err != nil {
			return nil, err
		}
		s.App.SprintStatus(&sprintB)
		sprint := sprintB.String()
		if strings.TrimSpace(sprint) == "" {
			sprint = "none"
		}
		pack := map[string]any{
			"briefing": sb.String(),
			"funnel":   funnelB.String(),
			"sprint":   sprint,
		}
		pb, _ := json.Marshal(pack)
		return map[string]any{
			"content": []map[string]string{{"type": "text", "text": string(pb)}},
		}, nil
	case "jarvis_rebalance":
		mode := "diff"
		if m, ok := args["mode"]; ok && m == "apply" {
			mode = "apply"
		}
		if err := s.App.Rebalance(&sb, mode == "apply"); err != nil {
			return toolErr(err)
		}

		return textResult(sb.String()), nil
	case "jarvis_sprint_start":
		ev, _ := args["event"].(string)
		if err := s.App.SprintStart(ev, &sb); err != nil {
			return toolErr(err)
		}

		return textResult(sb.String()), nil
	case "jarvis_optimize":
		domain, _ := args["domain"].(string)
		full, _ := args["full"].(bool)
		if err := s.App.Optimize(&sb, domain); err != nil {
			return toolErr(err)
		}
		if full {
			fmt.Fprintln(&sb, "\n── phase 2: retention tuning ──")
			if err := s.App.Tune(true, &sb); err != nil {
				return toolErr(err)
			}
		}
		return textResult(sb.String()), nil
	case "jarvis_funnel":
		if err := s.App.FunnelAnalytics(&sb); err != nil {
			return toolErr(err)
		}

		return textResult(sb.String()), nil
	case "jarvis_sync":
		err = s.App.Sync(&sb)
	default:
		return nil, fmt.Errorf("unknown tool %q", cp.Name)
	}

	if err != nil {
		return map[string]any{
			"content": []map[string]string{{"type": "text", "text": err.Error()}},
			"isError": true,
		}, nil
	}
	return map[string]any{
		"content": []map[string]string{{"type": "text", "text": strings.TrimRight(sb.String(), "\n")}},
	}, nil
}

func assembleSpec(args map[string]any) string {
	spec := ""
	if v, ok := args["type"]; ok {
		spec += fmt.Sprint(v) + " "
	}
	if v, ok := args["domain"]; ok {
		spec += fmt.Sprint(v) + " "
	}
	if v, ok := args["due"]; ok {
		spec += "due " + fmt.Sprint(v) + " "
	}
	if v, ok := args["by"]; ok {
		spec += "by " + fmt.Sprint(v) + " "
	}
	if v, ok := args["est_minutes"]; ok {
		spec += fmt.Sprintf("%vm ", v)
	} else if v, ok := args["minutes"]; ok {
		spec += fmt.Sprintf("%vm ", v)
	}
	if v, ok := args["title"]; ok {
		spec += "\"" + fmt.Sprint(v) + "\" "
	}
	return strings.TrimSpace(spec)
}

func strSchema(props map[string]string, required []string) map[string]any {
	p := map[string]any{}
	for k, desc := range props {
		p[k] = map[string]string{"type": "string", "description": desc}
	}
	return map[string]any{
		"type":       "object",
		"properties": p,
		"required":   required,
	}
}

func numProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func (s *Server) tools() []toolDef {
	addProps := map[string]any{
		"type":    map[string]any{"type": "string", "enum": []string{"recall", "redo", "sla", "cadence", "milestone"}, "description": "item type"},
		"domain":  map[string]any{"type": "string", "enum": []string{"hunt", "math", "dsa", "work", "research"}},
		"title":   map[string]any{"type": "string", "description": "short title"},
		"due":     map[string]any{"type": "string", "description": "for sla: today|tomorrow|mon..sun"},
		"by":      map[string]any{"type": "string", "description": "for milestone: e.g. oct31"},
		"minutes": numProp("estimated minutes (also accepts est_minutes)"),
	}
	return []toolDef{
		{Name: "jarvis_briefing", Description: "Mohit\x27s full daily briefing. ALWAYS call this before answering any status/progress question — it contains overdue SLAs, due reviews, forecast, pipeline, streaks, milestones.", InputSchema: strSchema(nil, nil)},
		{Name: "jarvis_what_now", Description: "single next best action right now", InputSchema: strSchema(nil, nil)},
		{Name: "jarvis_add", Description: "add a tracked item", InputSchema: addProps},
		{Name: "jarvis_done", Description: "mark an sla/cadence/milestone complete by fuzzy title", InputSchema: strSchema(map[string]string{"query": "fuzzy title match"}, []string{"query"})},
		{Name: "jarvis_grade", Description: "grade a spaced item: grade in 1-4 or again|hard|good|easy", InputSchema: strSchema(map[string]string{"item": "id or title words", "grade": "again|hard|good|easy"}, []string{"item", "grade"})},
		{Name: "jarvis_capture", Description: "capture a note into inbox; inline #tags supported", InputSchema: strSchema(map[string]string{"text": "the note"}, []string{"text"})},
		{Name: "jarvis_search", Description: "full-text search over items, notes, journal, corpus", InputSchema: strSchema(map[string]string{"query": "search text"}, []string{"query"})},
		{Name: "jarvis_remember", Description: "everything jarvis knows about a topic, grouped by source with wikilinks", InputSchema: strSchema(map[string]string{"topic": "topic"}, []string{"topic"})},
		{Name: "jarvis_inbox_promote", Description: "promote an inbox capture (by line number) to a recall card in a domain", InputSchema: strSchema(map[string]string{"line": "inbox line number as shown", "domain": "target domain"}, []string{"line", "domain"})},
		{Name: "jarvis_context_pack", Description: "ONE-CALL context payload: briefing + funnel + sprint + decay forecast + open-loop count as JSON. Prefer this over multiple calls when the model needs full situational awareness.", InputSchema: strSchema(nil, nil)},
		{Name: "jarvis_pipeline", Description: "job application pipeline view + funnel stats", InputSchema: strSchema(nil, nil)},
		{Name: "jarvis_index", Description: "index external markdown dirs into search brain (read-only, no duplication); dirs = space-separated paths", InputSchema: strSchema(map[string]string{"dirs": "space-separated directory paths"}, []string{"dirs"})},
		{Name: "jarvis_sync", Description: "pull gmail inbox into application pipeline (IMAP; needs .env creds)", InputSchema: strSchema(nil, nil)},
		{Name: "jarvis_rebalance", Description: "flatten over-budget forecast days by shifting stable items; pass mode=apply to persist. Retention floors respected.", InputSchema: map[string]any{"type": "object", "properties": map[string]any{"mode": map[string]any{"type": "string", "enum": []string{"diff", "apply"}}}}},
		{Name: "jarvis_sprint_start", Description: "exam-sprint: raise retention +5% for an event's domains until the event date", InputSchema: strSchema(map[string]string{"event": "event name or prefix"}, []string{"event"})},
		{Name: "jarvis_optimize", Description: "fit FSRS memory weights to grading history; add full=true to also tune retention. Unlocks at 120+ scored reviews.", InputSchema: map[string]any{"type": "object", "properties": map[string]any{"domain": map[string]any{"type": "string"}, "full": map[string]any{"type": "boolean"}}}},
		{Name: "jarvis_funnel", Description: "weekly pipeline movement, outcome mix, response latency, warm channels — call before channel-strategy advice", InputSchema: strSchema(nil, nil)},
	}
}

func toolErr(err error) (any, error) {
	return map[string]any{
		"content": []map[string]string{{"type": "text", "text": err.Error()}},
		"isError": true,
	}, nil
}

func textResult(s string) any {
	return map[string]any{
		"content": []map[string]string{{"type": "text", "text": strings.TrimRight(s, "\n")}},
	}
}
