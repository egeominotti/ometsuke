package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func simulateJudge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model     string
		Questions map[string]struct{ Type string }
	}
	if !receiveJSON(w, r, &req, 1<<20) {
		return
	}
	if req.Model == "" || len(req.Questions) == 0 {
		http.Error(w, "expected a judge question", 400)
		return
	}
	answers := make(map[string]any, len(req.Questions))
	for key, q := range req.Questions {
		if q.Type != "noul" {
			http.Error(w, "this simulator accepts noul questions", 400)
			return
		}
		answers[key] = map[string]any{"type": "noul", "noul": 0.94}
	}
	replyJSON(w, map[string]any{"model": req.Model, "answers": answers, "usage": map[string]int{"input_tokens": 16, "output_tokens": 0}})
}

func simulateChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Messages []struct{ Role, Content string }
		Format   struct {
			JSONSchema struct{ Schema json.RawMessage } `json:"json_schema"`
		} `json:"response_format"`
	}
	if !receiveJSON(w, r, &req, 1<<20) {
		return
	}
	if len(req.Messages) < 2 || req.Messages[0].Role != "system" {
		http.Error(w, "expected simulation messages", 400)
		return
	}
	system := req.Messages[0].Content
	schema := req.Format.JSONSchema.Schema
	if len(schema) == 0 {
		_, tail, _ := strings.Cut(system, " Match this JSON Schema: ")
		schema = json.RawMessage(tail)
	}
	var shape struct{ Properties map[string]json.RawMessage }
	if json.Unmarshal(schema, &shape) != nil || shape.Properties["claims"] == nil {
		http.Error(w, "expected an Ometsuke answer schema", 400)
		return
	}
	text := "The first numbered observation is available for review in this simulation."
	if strings.Contains(system, "INSUFFICIENT") {
		text = "INSUFFICIENT"
	}
	claim := map[string]any{"text": text, "refs": []int{1}}
	content := map[string]any{"claims": []any{claim}}
	if shape.Properties["title"] != nil {
		content["title"] = "Simulated observation"
		content["reason"] = "Open the cited evidence to inspect the recording."
	}
	body, _ := json.Marshal(content)
	message := map[string]string{"role": "assistant", "content": string(body)}
	choice := map[string]any{"finish_reason": "stop", "message": message}
	replyJSON(w, map[string]any{"choices": []any{choice}, "usage": map[string]int{"prompt_tokens": 16, "completion_tokens": 12}})
}
