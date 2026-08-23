package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/ai"
)

func (a *App) Ask(question string, w io.Writer) error {
	if strings.TrimSpace(question) == "" {
		return fmt.Errorf("empty question")
	}
	if !a.Cfg.HasAI() {
		fmt.Fprintln(w, "ai plugin not configured — add JARVIS_AI_BASE_URL, JARVIS_AI_MODEL (and optionally")
		fmt.Fprintln(w, "JARVIS_AI_API_KEY) to .env. Any OpenAI-compatible endpoint works, including local Ollama.")
		return nil
	}

	var contextBuf bytes.Buffer
	a.renderBriefing(&contextBuf)
	var rememberBuf bytes.Buffer
	seen := map[string]bool{}
	keywords := strings.Fields(strings.ToLower(question))
	for _, kw := range keywords {
		if len(kw) < 4 {
			continue
		}
		hits, err := a.Brain.Search(kw, 5)
		if err != nil {
			continue
		}
		for _, h := range hits {
			key := h.Source + ":" + h.Title
			if seen[key] {
				continue
			}
			seen[key] = true
			fmt.Fprintf(&rememberBuf, "- [%s] %s\n", h.Source, h.Title)
		}
	}

	systemPrompt := `You are jarvis, Mohit's personal assistant embedded in his CLI. You answer questions about his schedule, interview prep, job hunt, and notes using ONLY the data below. Be concise and specific; cite numbers from the data when relevant. If the data doesn't contain the answer, say so plainly.

=== TODAY'S BRIEFING ===
` + contextBuf.String()
	if rememberBuf.Len() > 0 {
		systemPrompt += "\n=== RELATED NOTES ===\n" + rememberBuf.String()
	}

	client := ai.New(a.Cfg.AIBaseURL, a.Cfg.AIAPIKey, a.Cfg.AIModel)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	answer, err := client.Complete(ctx, []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: question},
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(w, answer)
	a.journalSection("ask", "Q: "+question)
	return nil
}
