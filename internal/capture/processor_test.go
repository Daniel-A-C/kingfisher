package capture

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Daniel-A-C/kingfisher/internal/board"
)

func TestHeuristicParse(t *testing.T) {
	b := &board.Board{
		Project: board.ProjectMeta{Name: "Kingfisher", Prefix: "KNG", NextID: 1},
		Columns: board.DefaultColumns(),
	}

	res := HeuristicParse("urgent: fix drag-and-drop glitch on empty columns #board #ux. Cards bounce back when dropped into still waters.", b, "ready")
	if res.UsedAI {
		t.Fatalf("expected UsedAI=false for heuristic parse")
	}
	if res.Priority != board.PriorityCritical {
		t.Fatalf("expected critical priority, got %s", res.Priority)
	}
	if res.Status != "ready" {
		t.Fatalf("expected ready status, got %s", res.Status)
	}
	if res.Title == "" || len(res.Tags) == 0 {
		t.Fatalf("expected non-empty title and tags, got %+v", res)
	}
}

func TestOllamaStructuredCapture(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]string{{"name": "qwen2.5:1.5b"}},
			})
		case "/api/chat":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": map[string]string{
					"content": `{"title":"Simplify capture with local LLM","status":"ready","priority":"high","tags":["ux","ai","capture"],"description":"Single input box processed by a small local open-source model."}`,
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	b := &board.Board{
		Project: board.ProjectMeta{Name: "Kingfisher", Prefix: "KNG", NextID: 1},
		Columns: board.DefaultColumns(),
	}
	cfg := Config{
		Enabled:        true,
		Provider:       "ollama",
		Endpoint:       srv.URL,
		Model:          "qwen2.5:1.5b",
		TimeoutSeconds: 5,
	}

	st := CheckStatus(context.Background(), cfg)
	if !st.Available || st.Model != "qwen2.5:1.5b" {
		t.Fatalf("unexpected status: %+v", st)
	}

	res := Process(context.Background(), cfg, "Capture should be simplified with a tiny local model", b, "backlog")
	if !res.UsedAI {
		t.Fatalf("expected UsedAI=true, got %+v", res)
	}
	if res.Title != "Simplify capture with local LLM" || res.Status != "ready" || res.Priority != "high" {
		t.Fatalf("unexpected structured result: %+v", res)
	}
}

func TestBatchMultiProjectCapture(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]string{{"name": "qwen2.5:1.5b"}},
			})
		case "/api/chat":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": map[string]string{
					"content": `{"items":[{"project":"rookery","title":"Fix wallpaper transition on wake","status":"ready","priority":"high","tags":["mac","wallpaper"],"description":"Ensure wallpaper fades smoothly after sleep."},{"project":"kingfisher","title":"Add keyboard navigation to cards","status":"backlog","priority":"medium","tags":["ux"],"description":"Support j/k/h/l navigation across Kanban columns."}]}`,
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	projects := []ProjectContext{
		{Slug: "kingfisher", Name: "Kingfisher", Prefix: "KNG", Columns: board.DefaultColumns()},
		{Slug: "rookery", Name: "Rookery", Prefix: "RKR", Columns: board.DefaultColumns()},
	}
	cfg := Config{Enabled: true, Provider: "ollama", Endpoint: srv.URL, Model: "qwen2.5:1.5b", TimeoutSeconds: 5}

	res := ProcessBatch(context.Background(), cfg, "1. Rookery: fix wallpaper wake bug\n2. Kingfisher: add j/k card nav", projects, "kingfisher", "ready")
	if !res.UsedAI || len(res.Items) != 2 {
		t.Fatalf("expected 2 AI items, got %+v", res)
	}
	if res.Items[0].ProjectSlug != "rookery" || res.Items[1].ProjectSlug != "kingfisher" {
		t.Fatalf("unexpected project routing: %+v", res.Items)
	}
	if res.Items[0].RawInput != "Rookery: fix wallpaper wake bug" {
		t.Fatalf("expected chunk-matched RawInput for item 0, got %q", res.Items[0].RawInput)
	}
	if res.Items[1].RawInput != "Kingfisher: add j/k card nav" {
		t.Fatalf("expected chunk-matched RawInput for item 1, got %q", res.Items[1].RawInput)
	}

	// Verify heuristic multi-item + project-routing fallback too
	fallback := HeuristicParseBatch("- Rookery: fix wallpaper fade\n- Corvidae: add spaced repetition", []ProjectContext{
		{Slug: "kingfisher", Name: "Kingfisher", Prefix: "KNG", Columns: board.DefaultColumns()},
		{Slug: "rookery", Name: "Rookery", Prefix: "RKR", Columns: board.DefaultColumns()},
		{Slug: "corvidae", Name: "Corvidae", Prefix: "CRV", Columns: board.DefaultColumns()},
	}, "kingfisher", "ready")
	if len(fallback.Items) != 2 {
		t.Fatalf("expected 2 heuristic items, got %+v", fallback)
	}
	if fallback.Items[0].ProjectSlug != "rookery" || fallback.Items[1].ProjectSlug != "corvidae" {
		t.Fatalf("unexpected heuristic routing: %+v", fallback.Items)
	}
	if fallback.Items[0].RawInput != "Rookery: fix wallpaper fade" {
		t.Fatalf("expected verbatim RawInput in heuristic item 0, got %q", fallback.Items[0].RawInput)
	}
}

func TestBatchRoutingGuardPreventsHallucinatedProjectSwitch(t *testing.T) {
	projects := []ProjectContext{
		{Slug: "kingfisher", Name: "Kingfisher", Prefix: "KNG"},
		{Slug: "rookery", Name: "Rookery", Prefix: "RKR"},
	}

	// Simulate a small local LLM hallucinating "kingfisher" when the user is on "rookery"
	// and didn't mention Kingfisher at all.
	modelJSON := `{"items":[{"project":"kingfisher","title":"Fix wallpaper wake fade","status":"ready","priority":"medium","tags":["mac"],"description":"Fix wallpaper wake fade"}]}`
	res, err := parseBatchModelJSON(modelJSON, "Fix wallpaper wake fade", projects, "rookery", "ready", "qwen2.5:1.5b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].ProjectSlug != "rookery" {
		t.Fatalf("expected routing guard to keep active project 'rookery', got %+v", res.Items)
	}

	// When the user explicitly mentions Kingfisher while on Rookery, cross-project routing still works.
	res2, err := parseBatchModelJSON(modelJSON, "For Kingfisher: fix wallpaper wake fade", projects, "rookery", "ready", "qwen2.5:1.5b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res2.Items) != 1 || res2.Items[0].ProjectSlug != "kingfisher" {
		t.Fatalf("expected explicit mention to route to 'kingfisher', got %+v", res2.Items)
	}
}

func TestValidateEndpointAndUTF8ContainsWord(t *testing.T) {
	if _, err := ValidateEndpoint("http://127.0.0.1:11434/"); err != nil {
		t.Fatalf("expected valid http endpoint, got %v", err)
	}
	if _, err := ValidateEndpoint("file:///etc/passwd"); err == nil {
		t.Fatalf("expected file:// endpoint to be rejected")
	}
	if _, err := ValidateEndpoint("not-a-url"); err == nil {
		t.Fatalf("expected bare string endpoint to be rejected")
	}

	// UTF-8 word boundary check (multi-byte letters adjacent to match)
	if containsWord("cafékingfisher", "kingfisher") {
		t.Fatalf("expected adjacent UTF-8 letter 'é' to fail word boundary check")
	}
	if !containsWord("café — kingfisher!", "kingfisher") {
		t.Fatalf("expected standalone word after UTF-8 punctuation to match")
	}
}

func TestOpenAIStatusInvalidJSONAndOllamaLazyFallback(t *testing.T) {
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not-json"))
	}))
	defer badSrv.Close()

	st := CheckStatus(context.Background(), Config{
		Enabled:  true,
		Provider: "openai",
		Endpoint: badSrv.URL,
		Model:    "local",
	})
	if st.Available {
		t.Fatalf("expected Available=false for invalid JSON from /v1/models, got %+v", st)
	}

	// Ollama 404 on configured model should lazily probe /api/tags and retry with available model
	tagsHits := 0
	fallbackSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			tagsHits++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]string{{"name": "llama3.2:1b"}},
			})
		case "/api/chat":
			var req struct {
				Model string `json:"model"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Model != "llama3.2:1b" {
				http.Error(w, "model not found", http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": map[string]string{
					"content": `{"title":"Fallback model succeeded","status":"ready","priority":"medium","tags":["ai"],"description":"Worked via fallback."}`,
				},
			})
		}
	}))
	defer fallbackSrv.Close()

	res := Process(context.Background(), Config{
		Enabled:        true,
		Provider:       "ollama",
		Endpoint:       fallbackSrv.URL,
		Model:          "missing-model",
		TimeoutSeconds: 5,
	}, "test lazy fallback", nil, "ready")
	if !res.UsedAI || res.Model != "llama3.2:1b" || tagsHits != 1 {
		t.Fatalf("expected lazy fallback to llama3.2:1b with 1 tags probe, got res=%+v tagsHits=%d", res, tagsHits)
	}
}
