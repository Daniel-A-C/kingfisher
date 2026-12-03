package capture

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Daniel-A-C/kingfisher/internal/board"
)

var (
	hashtagRe        = regexp.MustCompile(`#([a-zA-Z0-9][a-zA-Z0-9_-]{0,24})`)
	listItemPrefixRe = regexp.MustCompile(`^\s*(?:[-*•]|\d+[.)])\s+`)
)

// HeuristicParse extracts a clean title, priority, column, tags, and description locally
// when no LLM server is running.
func HeuristicParse(rawContext string, b *board.Board, defaultStatus string) Result {
	raw := strings.TrimSpace(rawContext)
	if defaultStatus == "" {
		defaultStatus = "ready"
	}

	lower := strings.ToLower(raw)

	// 1. Extract explicit #hashtags
	var tags []string
	for _, m := range hashtagRe.FindAllStringSubmatch(raw, -1) {
		tags = append(tags, strings.ToLower(m[1]))
	}
	cleanedText := strings.TrimSpace(hashtagRe.ReplaceAllString(raw, ""))

	// 2. Infer priority
	priority := board.PriorityMedium
	switch {
	case containsAny(lower, "critical", "urgent", "asap", "blocker", "p0", "crash", "broken"):
		priority = board.PriorityCritical
	case containsAny(lower, "high priority", "important", "high:", "p1", "soon"):
		priority = board.PriorityHigh
	case containsAny(lower, "low priority", "someday", "maybe", "nit", "minor", "nice to have"):
		priority = board.PriorityLow
	}

	// 3. Infer status/column
	status := defaultStatus
	switch {
	case containsAny(lower, "backlog", "someday", "later", "eventually", "idea:"):
		if b == nil || b.HasColumn("backlog") {
			status = "backlog"
		}
	case containsAny(lower, "in progress", "working on", "currently", "in flight"):
		if b == nil || b.HasColumn("active") {
			status = "active"
		}
	}

	// 4. Infer helpful domain tags if few explicit hashtags were given
	keywordTags := []struct {
		tag      string
		keywords []string
	}{
		{"bug", []string{"bug", "fix", "crash", "broken", "glitch", "error"}},
		{"ux", []string{"ui", "ux", "css", "layout", "modal", "button", "design", "style"}},
		{"cli", []string{"cli", "terminal", "command", "flag"}},
		{"ai", []string{"llm", "model", "ollama", "prompt", "agent"}},
		{"perf", []string{"perf", "slow", "fast", "latency", "memory", "optimize"}},
		{"docs", []string{"readme", "docs", "documentation"}},
	}
	for _, kt := range keywordTags {
		if len(tags) >= 4 {
			break
		}
		if containsAny(lower, kt.keywords...) {
			tags = append(tags, kt.tag)
		}
	}

	// 5. Derive crisp title from first line/sentence
	title, desc := splitTitleAndDescription(cleanedText)
	if title == "" {
		title = "Untitled note"
	}

	return Result{
		Title:       title,
		Status:      status,
		Priority:    priority,
		Tags:        cleanTags(tags),
		Description: desc,
		RawInput:    raw,
		UsedAI:      false,
	}
}

// HeuristicParseBatch splits multi-item lists/paragraphs and routes each item to a matching project
// when no local LLM is available.
func HeuristicParseBatch(rawContext string, projects []ProjectContext, defaultProjectSlug, defaultStatus string) BatchResult {
	chunks := splitMultiItemChunks(rawContext)
	items := make([]Result, 0, len(chunks))

	for _, chunk := range chunks {
		proj := matchProjectInText(chunk, projects, defaultProjectSlug)
		b := &board.Board{Columns: proj.Columns}
		if len(b.Columns) == 0 {
			b.Columns = board.DefaultColumns()
		}
		res := HeuristicParse(chunk, b, defaultStatus)
		res.ProjectSlug = proj.Slug
		items = append(items, res)
	}

	return BatchResult{Items: items, UsedAI: false}
}

func splitTitleAndDescription(text string) (string, string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", ""
	}

	lines := strings.Split(text, "\n")
	firstLine := strings.TrimSpace(lines[0])
	// Strip leading priority/type prefixes like "urgent: " or "todo: "
	for _, pfx := range []string{"urgent:", "critical:", "high:", "low:", "todo:", "idea:", "bug:"} {
		if strings.HasPrefix(strings.ToLower(firstLine), pfx) {
			firstLine = strings.TrimSpace(firstLine[len(pfx):])
		}
	}

	// If first line has multiple sentences, use the first sentence for the title
	title := firstLine
	if idx := strings.IndexAny(firstLine, ".!?"); idx > 12 && idx < 80 {
		title = strings.TrimSpace(firstLine[:idx])
	}
	if len([]rune(title)) > 72 {
		rs := []rune(title)
		cut := 72
		for cut > 40 && !unicode.IsSpace(rs[cut]) {
			cut--
		}
		title = strings.TrimSpace(string(rs[:cut])) + "…"
	}

	// Capitalize first letter
	if rs := []rune(title); len(rs) > 0 {
		rs[0] = unicode.ToUpper(rs[0])
		title = string(rs)
	}

	if title == text {
		return title, ""
	}
	return title, text
}

func cleanTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, len(tags))
	for _, tg := range tags {
		s := strings.ToLower(strings.TrimSpace(tg))
		s = strings.TrimPrefix(s, "#")
		s = strings.ReplaceAll(s, " ", "-")
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
		if len(out) >= 5 {
			break
		}
	}
	return out
}

func containsAny(haystack string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(haystack, n) {
			return true
		}
	}
	return false
}

func splitMultiItemChunks(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	lines := strings.Split(raw, "\n")
	listLineCount := 0
	for _, l := range lines {
		if listItemPrefixRe.MatchString(l) {
			listLineCount++
		}
	}

	// If 2+ bullet/numbered lines exist, split per list item
	if listLineCount >= 2 {
		var chunks []string
		var cur []string
		for _, l := range lines {
			trimmed := strings.TrimSpace(l)
			if trimmed == "" {
				continue
			}
			if listItemPrefixRe.MatchString(l) {
				if len(cur) > 0 {
					chunks = append(chunks, strings.Join(cur, "\n"))
				}
				cur = []string{strings.TrimSpace(listItemPrefixRe.ReplaceAllString(l, ""))}
			} else {
				cur = append(cur, trimmed)
			}
		}
		if len(cur) > 0 {
			chunks = append(chunks, strings.Join(cur, "\n"))
		}
		if len(chunks) > 0 {
			return chunks
		}
	}

	// Fallback: split on blank-line paragraphs if 2+ distinct paragraphs exist
	if paras := strings.Split(raw, "\n\n"); len(paras) >= 2 {
		var out []string
		for _, p := range paras {
			if s := strings.TrimSpace(p); s != "" {
				out = append(out, s)
			}
		}
		if len(out) >= 2 {
			return out
		}
	}

	return []string{raw}
}

func bestMatchingChunk(chunks []string, title, projectName, desc string) string {
	if len(chunks) <= 1 {
		if len(chunks) == 1 {
			return chunks[0]
		}
		return ""
	}
	queryTokens := tokenizeWords(title + " " + projectName + " " + desc)
	bestIdx := -1
	bestScore := 0
	for i, ch := range chunks {
		chLower := strings.ToLower(ch)
		score := 0
		for tok := range queryTokens {
			if strings.Contains(chLower, tok) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if bestIdx >= 0 && bestScore > 0 {
		return chunks[bestIdx]
	}
	return ""
}

func tokenizeWords(s string) map[string]bool {
	out := map[string]bool{}
	var cur []rune
	flush := func() {
		if len(cur) >= 3 {
			out[strings.ToLower(string(cur))] = true
		}
		cur = nil
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur = append(cur, r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func textMentionsProject(text string, p ProjectContext) bool {
	lower := strings.ToLower(text)
	for _, candidate := range []string{p.Name, p.Slug, p.Prefix} {
		c := strings.ToLower(strings.TrimSpace(candidate))
		if len(c) >= 2 && containsWord(lower, c) {
			return true
		}
	}
	return false
}

func matchProjectInText(text string, projects []ProjectContext, defaultSlug string) ProjectContext {
	lower := strings.ToLower(text)
	for _, p := range projects {
		name := strings.ToLower(strings.TrimSpace(p.Name))
		slug := strings.ToLower(strings.TrimSpace(p.Slug))
		if len(name) >= 3 && containsWord(lower, name) {
			return p
		}
		if len(slug) >= 3 && slug != name && containsWord(lower, slug) {
			return p
		}
	}
	return resolveProject("", projects, defaultSlug)
}

func containsWord(haystack, word string) bool {
	if word == "" {
		return false
	}
	idx := strings.Index(haystack, word)
	for idx >= 0 {
		beforeOK := idx == 0
		if !beforeOK {
			r, _ := utf8.DecodeLastRuneInString(haystack[:idx])
			beforeOK = !unicode.IsLetter(r)
		}
		afterIdx := idx + len(word)
		afterOK := afterIdx >= len(haystack)
		if !afterOK {
			r, _ := utf8.DecodeRuneInString(haystack[afterIdx:])
			afterOK = !unicode.IsLetter(r)
		}
		if beforeOK && afterOK {
			return true
		}
		next := strings.Index(haystack[idx+1:], word)
		if next < 0 {
			break
		}
		idx = idx + 1 + next
	}
	return false
}
