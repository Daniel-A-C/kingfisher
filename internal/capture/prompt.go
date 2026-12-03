package capture

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Daniel-A-C/kingfisher/internal/board"
)

func stripCodeFences(raw string) string {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	return strings.TrimSpace(cleaned)
}

func buildPrompt(rawContext string, b *board.Board, defaultStatus string) (string, string) {
	var cols []string
	var existingTags []string
	projectName := "Project"

	if b != nil {
		if b.Project.Name != "" {
			projectName = b.Project.Name
		}
		for _, c := range b.Columns {
			cols = append(cols, fmt.Sprintf("%s (%s)", c.ID, c.Name))
		}
		existingTags = CollectBoardTags(b, 0)
	}
	if len(cols) == 0 {
		cols = []string{"backlog (Backlog)", "ready (Ready to Dive)", "active (In Flight)", "done (Landed)"}
	}

	sys := fmt.Sprintf(`You are a fast, concise task-triage assistant for the local project board "%s".
Convert the user's raw note into a single well-structured Kanban ticket.
Return ONLY valid JSON with these exact keys:
- "title": string (concise, imperative, <= 70 characters)
- "status": string (must be one of the column IDs: %s; default to "%s" unless the text implies another stage like backlog/someday or active/in-progress)
- "priority": string (one of: "low", "medium", "high", "critical")
- "tags": array of 1 to 4 short lowercase kebab-case tags (reuse existing tags when relevant: [%s])
- "description": string (cleanly formatted, concise markdown capturing all details/acceptance criteria from the user's input without inventing requirements)`,
		projectName,
		strings.Join(cols, ", "),
		defaultStatus,
		strings.Join(existingTags, ", "),
	)

	return sys, rawContext
}

func parseModelJSON(raw, fallbackContext string, b *board.Board, defaultStatus, modelName string) (Result, error) {
	cleaned := stripCodeFences(raw)

	// Extract outermost JSON object if wrapped in stray prose
	if start := strings.Index(cleaned, "{"); start >= 0 {
		if end := strings.LastIndex(cleaned, "}"); end > start {
			cleaned = cleaned[start : end+1]
		}
	}

	var parsed struct {
		Title       string   `json:"title"`
		Status      string   `json:"status"`
		Priority    string   `json:"priority"`
		Tags        []string `json:"tags"`
		Description string   `json:"description"`
	}
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return Result{}, fmt.Errorf("parse model json: %w", err)
	}

	title := strings.TrimSpace(parsed.Title)
	if title == "" {
		return Result{}, fmt.Errorf("model returned empty title")
	}

	status := strings.ToLower(strings.TrimSpace(parsed.Status))
	if b != nil && !b.HasColumn(status) {
		status = defaultStatus
	}
	if status == "" {
		status = defaultStatus
	}

	desc := strings.TrimSpace(parsed.Description)
	if desc == "" {
		desc = strings.TrimSpace(fallbackContext)
	}

	return Result{
		Title:       title,
		Status:      status,
		Priority:    board.NormalizePriority(parsed.Priority),
		Tags:        cleanTags(parsed.Tags),
		Description: desc,
		RawInput:    strings.TrimSpace(fallbackContext),
		UsedAI:      true,
		Model:       modelName,
	}, nil
}

func buildBatchPrompt(rawContext string, projects []ProjectContext, defaultProjectSlug, defaultStatus string) (string, string) {
	var projLines []string
	for _, p := range projects {
		var colIDs []string
		for _, c := range p.Columns {
			colIDs = append(colIDs, c.ID)
		}
		if len(colIDs) == 0 {
			colIDs = []string{"backlog", "ready", "active", "done"}
		}
		line := fmt.Sprintf(`- slug: "%s" | name: "%s" | prefix: "%s" | columns: [%s]`,
			p.Slug, p.Name, p.Prefix, strings.Join(colIDs, ", "))
		if len(p.Tags) > 0 {
			line += fmt.Sprintf(" | existing_tags: [%s]", strings.Join(p.Tags, ", "))
		}
		projLines = append(projLines, line)
	}

	sys := fmt.Sprintf(`You are a fast, precise project-routing and task-triage assistant.
Current active project (default): "%s"
Available projects:
%s

Rules:
1. Only route a task to a DIFFERENT project if the user's text explicitly mentions that project by name, slug, or prefix. Otherwise ALWAYS assign it to the current active project "%s".
2. If the user describes MULTIPLE distinct tasks, bugs, or ideas (for the same project or different projects), split them into separate objects in the "items" array. If it is one task with supporting details, return 1 object in "items".
3. For each item, also include "raw_excerpt": the exact verbatim portion of the user's original message that corresponds to that ticket (copy it word-for-word without rewriting or omitting details).
4. Return ONLY valid JSON with this exact shape:
{
  "items": [
    {
      "project": "<project slug>",
      "title": "<concise imperative title, <= 70 chars>",
      "status": "<valid column id for that project; default %s>",
      "priority": "low | medium | high | critical",
      "tags": ["tag1", "tag2"],
      "description": "<cleanly formatted concise summary capturing the key intent>",
      "raw_excerpt": "<verbatim portion of the user's original message for this ticket>"
    }
  ]
}`, defaultProjectSlug, strings.Join(projLines, "\n"), defaultProjectSlug, defaultStatus)

	return sys, rawContext
}

type rawModelItem struct {
	Project     string   `json:"project"`
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Priority    string   `json:"priority"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	RawExcerpt  string   `json:"raw_excerpt"`
}

func parseBatchModelJSON(raw, fallbackContext string, projects []ProjectContext, defaultProjectSlug, defaultStatus, modelName string) (BatchResult, error) {
	cleaned := stripCodeFences(raw)

	var rawItems []rawModelItem

	// Shape 1: {"items": [...]}
	var wrapper struct {
		Items []rawModelItem `json:"items"`
	}
	if err := json.Unmarshal([]byte(cleaned), &wrapper); err == nil && len(wrapper.Items) > 0 {
		rawItems = wrapper.Items
	}

	// Shape 2: bare JSON array [...]
	if len(rawItems) == 0 {
		var arr []rawModelItem
		if err := json.Unmarshal([]byte(cleaned), &arr); err == nil && len(arr) > 0 {
			rawItems = arr
		}
	}

	// Shape 3: single JSON object {...}
	if len(rawItems) == 0 {
		if start := strings.Index(cleaned, "{"); start >= 0 {
			if end := strings.LastIndex(cleaned, "}"); end > start {
				sub := cleaned[start : end+1]
				if err := json.Unmarshal([]byte(sub), &wrapper); err == nil && len(wrapper.Items) > 0 {
					rawItems = wrapper.Items
				} else {
					var single rawModelItem
					if err := json.Unmarshal([]byte(sub), &single); err == nil && strings.TrimSpace(single.Title) != "" {
						rawItems = []rawModelItem{single}
					}
				}
			}
		}
	}

	if len(rawItems) == 0 {
		return BatchResult{}, fmt.Errorf("model returned no valid items")
	}

	trimmedOriginal := strings.TrimSpace(fallbackContext)
	chunks := splitMultiItemChunks(trimmedOriginal)
	results := make([]Result, 0, len(rawItems))
	for _, it := range rawItems {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		proj := resolveProject(it.Project, projects, defaultProjectSlug)
		status := resolveColumnStatus(it.Status, proj.Columns, defaultStatus)
		desc := strings.TrimSpace(it.Description)
		if desc == "" && len(rawItems) == 1 {
			desc = trimmedOriginal
		}

		// Preserve verbatim original human input:
		// - Single ticket: always keep the full original message verbatim (no LLM paraphrase loss).
		// - Multi-ticket: use the model's verbatim raw_excerpt if present, else best-matching chunk, else full original.
		rawInput := trimmedOriginal
		if len(rawItems) > 1 {
			if ex := strings.TrimSpace(it.RawExcerpt); ex != "" {
				rawInput = ex
			} else if matched := bestMatchingChunk(chunks, title, proj.Name, desc); matched != "" {
				rawInput = matched
			}
		}

		// Deterministic routing guard: only allow small local LLMs to route away from the
		// active default project when the user's text actually mentions that other project.
		if defaultProjectSlug != "" && !strings.EqualFold(proj.Slug, defaultProjectSlug) {
			if !textMentionsProject(rawInput, proj) {
				proj = resolveProject("", projects, defaultProjectSlug)
				status = resolveColumnStatus(it.Status, proj.Columns, defaultStatus)
			}
		}

		results = append(results, Result{
			ProjectSlug: proj.Slug,
			Title:       title,
			Status:      status,
			Priority:    board.NormalizePriority(it.Priority),
			Tags:        cleanTags(it.Tags),
			Description: desc,
			RawInput:    rawInput,
			UsedAI:      true,
			Model:       modelName,
		})
	}

	if len(results) == 0 {
		return BatchResult{}, fmt.Errorf("no valid tasks after normalization")
	}
	return BatchResult{Items: results, UsedAI: true, Model: modelName}, nil
}

func resolveProject(hint string, projects []ProjectContext, defaultSlug string) ProjectContext {
	q := strings.ToLower(strings.TrimSpace(hint))
	if q != "" {
		for _, p := range projects {
			if strings.EqualFold(p.Slug, q) || strings.EqualFold(p.Name, q) || strings.EqualFold(p.Prefix, q) {
				return p
			}
		}
		// Partial substring match on name/slug
		for _, p := range projects {
			if strings.Contains(strings.ToLower(p.Name), q) || strings.Contains(strings.ToLower(p.Slug), q) {
				return p
			}
		}
	}
	for _, p := range projects {
		if strings.EqualFold(p.Slug, defaultSlug) {
			return p
		}
	}
	return projects[0]
}

func resolveColumnStatus(status string, cols []board.Column, defaultStatus string) string {
	s := strings.ToLower(strings.TrimSpace(status))
	for _, c := range cols {
		if strings.EqualFold(c.ID, s) || strings.EqualFold(c.Name, s) {
			return c.ID
		}
	}
	for _, c := range cols {
		if strings.EqualFold(c.ID, defaultStatus) {
			return c.ID
		}
	}
	if len(cols) > 0 {
		return cols[0].ID
	}
	return "ready"
}
