package capture

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Daniel-A-C/kingfisher/internal/board"
)

const maxResponseBodyBytes = 4 << 20 // 4 MiB cap on LLM HTTP responses

// sharedHTTPClient reuses TCP keep-alive connections and refuses automatic HTTP redirects.
// Per-request timeouts are controlled via context.WithTimeout.
var sharedHTTPClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type httpStatusError struct {
	provider   string
	statusCode int
	body       string
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("%s HTTP %d: %s", e.provider, e.statusCode, e.body)
}

// CheckStatus probes the configured local model endpoint quickly (600ms timeout).
func CheckStatus(ctx context.Context, cfg Config) Status {
	cfg = cfg.normalized()
	st := Status{
		Provider: cfg.Provider,
		Model:    cfg.Model,
		Endpoint: cfg.Endpoint,
		Models:   []string{},
	}
	if !cfg.Enabled {
		st.Message = "Local AI disabled (using fast heuristic parser)"
		return st
	}
	endpoint, err := ValidateEndpoint(cfg.Endpoint)
	if err != nil {
		st.Message = err.Error()
		return st
	}
	cfg.Endpoint = endpoint

	probeCtx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
	defer cancel()

	if strings.EqualFold(cfg.Provider, "openai") {
		req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, cfg.Endpoint+"/v1/models", nil)
		if err != nil {
			st.Message = "Local OpenAI-compatible server unavailable"
			return st
		}
		resp, err := sharedHTTPClient.Do(req)
		if err != nil {
			st.Message = "Local server offline — heuristic fallback active"
			return st
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var parsed struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBodyBytes)).Decode(&parsed); err != nil {
				st.Message = "Could not parse OpenAI-compatible models response"
				return st
			}
			for _, m := range parsed.Data {
				st.Models = append(st.Models, m.ID)
			}
			st.Available = true
			st.Message = fmt.Sprintf("Connected to %s (%s)", cfg.Provider, cfg.Model)
			return st
		}
		st.Message = fmt.Sprintf("Server returned HTTP %d", resp.StatusCode)
		return st
	}

	// Default: Ollama (/api/tags)
	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, cfg.Endpoint+"/api/tags", nil)
	if err != nil {
		st.Message = "Ollama unavailable"
		return st
	}
	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		st.Message = "Ollama not running — heuristic fallback active"
		return st
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		st.Message = fmt.Sprintf("Ollama returned HTTP %d", resp.StatusCode)
		return st
	}

	var tagsResp struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBodyBytes)).Decode(&tagsResp); err != nil {
		st.Message = "Could not parse Ollama models"
		return st
	}

	hasConfigured := false
	for _, m := range tagsResp.Models {
		st.Models = append(st.Models, m.Name)
		if m.Name == cfg.Model || strings.HasPrefix(m.Name, cfg.Model+":") {
			hasConfigured = true
		}
	}

	if hasConfigured {
		st.Available = true
		st.Message = fmt.Sprintf("Local AI ready (%s)", cfg.Model)
		return st
	}
	if len(st.Models) > 0 {
		st.Available = true
		st.Model = st.Models[0]
		st.Message = fmt.Sprintf("Local AI ready (%s)", st.Model)
		return st
	}

	st.Message = fmt.Sprintf("Ollama running, pull %s to enable AI capture", cfg.Model)
	return st
}

func invokeChatCompletion(ctx context.Context, cfg Config, sysPrompt, userPrompt string, minTimeout time.Duration) (content string, modelUsed string, err error) {
	endpoint, err := ValidateEndpoint(cfg.Endpoint)
	if err != nil {
		return "", "", err
	}
	cfg.Endpoint = endpoint

	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout < minTimeout {
		timeout = minTimeout
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	modelName := cfg.Model
	if strings.EqualFold(cfg.Provider, "openai") {
		content, err = callOpenAICompat(reqCtx, sharedHTTPClient, cfg.Endpoint, modelName, sysPrompt, userPrompt)
		return content, modelName, err
	}

	// Call Ollama directly without an extra /api/tags round-trip on the happy path.
	// If the configured model is missing (HTTP 404), probe /api/tags once and retry with the first available model.
	content, err = callOllama(reqCtx, sharedHTTPClient, cfg.Endpoint, modelName, sysPrompt, userPrompt)
	if err != nil {
		var statusErr *httpStatusError
		if errors.As(err, &statusErr) && statusErr.statusCode == http.StatusNotFound {
			st := CheckStatus(reqCtx, cfg)
			if st.Available && st.Model != "" && st.Model != modelName {
				modelName = st.Model
				content, err = callOllama(reqCtx, sharedHTTPClient, cfg.Endpoint, modelName, sysPrompt, userPrompt)
			}
		}
	}
	return content, modelName, err
}

func callLocalLLM(ctx context.Context, cfg Config, rawContext string, b *board.Board, defaultStatus string) (Result, error) {
	sysPrompt, userPrompt := buildPrompt(rawContext, b, defaultStatus)
	content, modelName, err := invokeChatCompletion(ctx, cfg, sysPrompt, userPrompt, 0)
	if err != nil {
		return Result{}, err
	}
	return parseModelJSON(content, rawContext, b, defaultStatus, modelName)
}

func callLocalLLMBatch(ctx context.Context, cfg Config, rawContext string, projects []ProjectContext, defaultProjectSlug, defaultStatus string) (BatchResult, error) {
	sysPrompt, userPrompt := buildBatchPrompt(rawContext, projects, defaultProjectSlug, defaultStatus)
	content, modelName, err := invokeChatCompletion(ctx, cfg, sysPrompt, userPrompt, 15*time.Second)
	if err != nil {
		return BatchResult{}, err
	}
	return parseBatchModelJSON(content, rawContext, projects, defaultProjectSlug, defaultStatus, modelName)
}

func callOllama(ctx context.Context, client *http.Client, endpoint, model, sysPrompt, userPrompt string) (string, error) {
	payload := map[string]any{
		"model":  model,
		"stream": false,
		"format": "json",
		"options": map[string]any{
			"temperature": 0.2,
		},
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", &httpStatusError{provider: "ollama", statusCode: resp.StatusCode, body: strings.TrimSpace(string(msg))}
	}

	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBodyBytes)).Decode(&out); err != nil {
		return "", err
	}
	return out.Message.Content, nil
}

func callOpenAICompat(ctx context.Context, client *http.Client, endpoint, model, sysPrompt, userPrompt string) (string, error) {
	payload := map[string]any{
		"model":           model,
		"temperature":     0.2,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", &httpStatusError{provider: "openai-compat", statusCode: resp.StatusCode, body: strings.TrimSpace(string(msg))}
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBodyBytes)).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("empty choices from local model")
	}
	return out.Choices[0].Message.Content, nil
}
