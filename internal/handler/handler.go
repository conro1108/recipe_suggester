package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

type Handler struct {
	ai *openai.Client
}

func New(apiKey string) *Handler {
	return &Handler{ai: openai.NewClient(apiKey)}
}

type SuggestRequest struct {
	Ingredients []string `json:"ingredients"`
}

type SuggestResponse struct {
	Meals []string `json:"meals"`
}

type RecipeRequest struct {
	Meal string `json:"meal"`
}

type RecipeResponse struct {
	Name        string   `json:"name"`
	Ingredients []string `json:"ingredients"`
	Steps       []string `json:"steps"`
}

func (h *Handler) Suggest(w http.ResponseWriter, r *http.Request) {
	var req SuggestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Ingredients) == 0 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	prompt := fmt.Sprintf(
		"I have these ingredients: %s. Suggest 5 meals I could make. Return a JSON object with a single key \"meals\" containing an array of meal name strings. No explanation, just JSON.",
		strings.Join(req.Ingredients, ", "),
	)

	content, err := h.chat(r.Context(), prompt)
	if err != nil {
		http.Error(w, "llm error", http.StatusInternalServerError)
		return
	}

	var resp SuggestResponse
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		http.Error(w, "failed to parse llm response", http.StatusInternalServerError)
		return
	}

	writeJSON(w, resp)
}

func (h *Handler) Recipe(w http.ResponseWriter, r *http.Request) {
	var req RecipeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Meal == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	prompt := fmt.Sprintf(
		"Give me a recipe for %s. Return a JSON object with keys: \"name\" (string), \"ingredients\" (array of strings), \"steps\" (array of strings). No explanation, just JSON.",
		req.Meal,
	)

	content, err := h.chat(r.Context(), prompt)
	if err != nil {
		http.Error(w, "llm error", http.StatusInternalServerError)
		return
	}

	var resp RecipeResponse
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		http.Error(w, "failed to parse llm response", http.StatusInternalServerError)
		return
	}

	writeJSON(w, resp)
}

func (h *Handler) chat(ctx context.Context, prompt string) (string, error) {
	resp, err := h.ai.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: "gpt-5-nano",
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
	})
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
