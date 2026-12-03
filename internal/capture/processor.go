package capture

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/Daniel-A-C/kingfisher/internal/board"
)

// Config controls the local open-source LLM used to structure raw captured context.
type Config struct {
	Enabled        bool   `json:"enabled"`
	Provider       string `json:"provider"` // "ollama" | "openai"
	Endpoint       string `json:"endpoint"`
	Model          string `json:"model"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

// Status describes the live availability of the configured local LLM runtime.
type Status struct {
	Available bool     `json:"available"`
	Provider  string   `json:"provider"`
	Model     string   `json:"model"`
	Endpoint  string   `json:"endpoint"`
	Models    []string `json:"models"`
	Message   string   `json:"message"`
}

// Result is a single structured task extracted from raw user context.
type Result struct {
	ProjectSlug string   `json:"project,omitempty"`
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Priority    string   `json:"priority"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	RawInput    string   `json:"raw_input,omitempty"`
	UsedAI      bool     `json:"used_ai"`
	Model       string   `json:"model,omitempty"`
}

// ProjectContext describes a known Kingfisher project for project-agnostic routing.
type ProjectContext struct {
	Slug    string
	Name    string
	Prefix  string
	Path    string
	Columns []board.Column
	Tags    []string
}

// BatchResult holds one or more structured tickets routed to their respective projects.
type BatchResult struct {
	Items  []Result `json:"items"`
	UsedAI bool     `json:"used_ai"`
	Model  string   `json:"model,omitempty"`
}

// DefaultConfig returns sensible defaults for a very small, fast local Ollama model.
func DefaultConfig() Config {
	return Config{
		Enabled:        true,
		Provider:       "ollama",
		Endpoint:       "http://127.0.0.1:11434",
		Model:          "qwen2.5:1.5b",
		TimeoutSeconds: 12,
	}
}

// ValidateEndpoint verifies that rawEndpoint is a valid http or https URL with a non-empty host.
func ValidateEndpoint(rawEndpoint string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(rawEndpoint), "/")
	if trimmed == "" {
		return "", fmt.Errorf("AI endpoint cannot be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid AI endpoint URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("AI endpoint must use http or https with a valid host")
	}
	return trimmed, nil
}

func (c Config) normalized() Config {
	def := DefaultConfig()
	if strings.TrimSpace(c.Provider) == "" {
		c.Provider = def.Provider
	}
	if strings.TrimSpace(c.Endpoint) == "" {
		c.Endpoint = def.Endpoint
	}
	c.Endpoint = strings.TrimRight(strings.TrimSpace(c.Endpoint), "/")
	if strings.TrimSpace(c.Model) == "" {
		c.Model = def.Model
	}
	if c.TimeoutSeconds <= 0 {
		c.TimeoutSeconds = def.TimeoutSeconds
	}
	return c
}

// CollectBoardTags extracts up to maxTags unique lowercase tags from a board's tasks.
func CollectBoardTags(b *board.Board, maxTags int) []string {
	if b == nil {
		return nil
	}
	seen := make(map[string]bool)
	var tags []string
	for _, t := range b.Tasks {
		for _, tg := range t.Tags {
			low := strings.ToLower(strings.TrimSpace(tg))
			if low == "" || seen[low] {
				continue
			}
			seen[low] = true
			tags = append(tags, low)
			if maxTags > 0 && len(tags) >= maxTags {
				return tags
			}
		}
	}
	return tags
}

// Process turns raw freeform user context into a structured board task using the local LLM,
// falling back seamlessly to HeuristicParse if the local model is unavailable.
func Process(ctx context.Context, cfg Config, rawContext string, b *board.Board, defaultStatus string) Result {
	rawContext = strings.TrimSpace(rawContext)
	cfg = cfg.normalized()

	if defaultStatus == "" || (b != nil && !b.HasColumn(defaultStatus)) {
		if b != nil && b.HasColumn("ready") {
			defaultStatus = "ready"
		} else if b != nil && len(b.Columns) > 0 {
			defaultStatus = b.Columns[0].ID
		} else {
			defaultStatus = "ready"
		}
	}

	if cfg.Enabled && rawContext != "" {
		if res, err := callLocalLLM(ctx, cfg, rawContext, b, defaultStatus); err == nil {
			return res
		}
	}

	return HeuristicParse(rawContext, b, defaultStatus)
}

// ProcessBatch processes freeform context across all known projects, automatically routing each
// item to the right project and splitting multiple distinct ideas into separate tickets.
func ProcessBatch(ctx context.Context, cfg Config, rawContext string, projects []ProjectContext, defaultProjectSlug, defaultStatus string) BatchResult {
	rawContext = strings.TrimSpace(rawContext)
	cfg = cfg.normalized()

	if len(projects) == 0 {
		single := Process(ctx, cfg, rawContext, nil, defaultStatus)
		return BatchResult{Items: []Result{single}, UsedAI: single.UsedAI, Model: single.Model}
	}

	if defaultProjectSlug == "" {
		defaultProjectSlug = projects[0].Slug
	}
	if defaultStatus == "" {
		defaultStatus = "ready"
	}

	if cfg.Enabled && rawContext != "" {
		if res, err := callLocalLLMBatch(ctx, cfg, rawContext, projects, defaultProjectSlug, defaultStatus); err == nil && len(res.Items) > 0 {
			return res
		}
	}

	return HeuristicParseBatch(rawContext, projects, defaultProjectSlug, defaultStatus)
}
