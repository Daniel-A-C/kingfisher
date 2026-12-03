package board

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	BoardFilename     = ".kingfisher.yaml"
	fileHeader        = "# Kingfisher Project Board — Local Only (gitignored)\n"
	maxBoardFileBytes = 10 << 20 // 10 MiB
)

// BoardPath returns the full path to .kingfisher.yaml inside projectDir.
func BoardPath(projectDir string) string {
	return filepath.Join(projectDir, BoardFilename)
}

// Exists reports whether projectDir contains a .kingfisher.yaml file.
func Exists(projectDir string) bool {
	info, err := os.Stat(BoardPath(projectDir))
	return err == nil && !info.IsDir()
}

// HashBytes returns the hex-encoded SHA-256 hash of data.
func HashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Parse unmarshals and validates raw .kingfisher.yaml bytes.
func Parse(data []byte) (*Board, error) {
	if len(data) > maxBoardFileBytes {
		return nil, fmt.Errorf("board data exceeds maximum size (%d bytes)", maxBoardFileBytes)
	}
	var b Board
	if err := yaml.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("parse board yaml: %w", err)
	}
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("validate board: %w", err)
	}
	return &b, nil
}

// Load reads, parses, and validates .kingfisher.yaml from projectDir.
// Returns the parsed Board and the SHA-256 hash of the raw file bytes.
func Load(projectDir string) (*Board, string, error) {
	path := BoardPath(projectDir)
	info, err := os.Stat(path)
	if err != nil {
		return nil, "", fmt.Errorf("stat %s: %w", path, err)
	}
	if info.Size() > maxBoardFileBytes {
		return nil, "", fmt.Errorf("%s exceeds maximum board size (%d bytes)", path, maxBoardFileBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read %s: %w", path, err)
	}

	b, err := Parse(data)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", path, err)
	}

	return b, HashBytes(data), nil
}

// Clone returns a deep copy of b safe to share across goroutines or serialize concurrently.
func (b *Board) Clone() *Board {
	if b == nil {
		return nil
	}
	cp := *b
	if b.Columns != nil {
		cp.Columns = make([]Column, len(b.Columns))
		copy(cp.Columns, b.Columns)
	}
	if b.Tasks != nil {
		cp.Tasks = make([]Task, len(b.Tasks))
		for i, t := range b.Tasks {
			if t.Tags != nil {
				tags := make([]string, len(t.Tags))
				copy(tags, t.Tags)
				t.Tags = tags
			}
			cp.Tasks[i] = t
		}
	}
	if b.Notes != nil {
		cp.Notes = make([]Note, len(b.Notes))
		copy(cp.Notes, b.Notes)
	}
	return &cp
}

// Marshal serializes a Board into clean YAML with the Kingfisher header.
func Marshal(b *Board) ([]byte, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.WriteString(fileHeader)

	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(b); err != nil {
		_ = enc.Close()
		return nil, fmt.Errorf("marshal yaml: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("close yaml encoder: %w", err)
	}

	return buf.Bytes(), nil
}

// SaveAtomic writes .kingfisher.yaml via a temporary file + fsync + os.Rename
// so external readers (like coding agents) never observe a partial write.
// Returns the SHA-256 hash of the written bytes.
func SaveAtomic(projectDir string, b *Board) (string, error) {
	data, err := Marshal(b)
	if err != nil {
		return "", err
	}

	target := BoardPath(projectDir)
	dir := filepath.Dir(target)

	f, err := os.CreateTemp(dir, ".kingfisher-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp board file: %w", err)
	}
	tmp := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return "", fmt.Errorf("chmod temp board file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return "", fmt.Errorf("write temp board file: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return "", fmt.Errorf("sync temp board file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("close temp board file: %w", err)
	}

	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("rename temp board file: %w", err)
	}

	return HashBytes(data), nil
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func applyStatusTransition(t *Task, status, now string) {
	t.Status = status
	if status == "done" {
		t.Pinned = false
		if t.CompletedAt == "" {
			t.CompletedAt = now
		}
	} else {
		t.CompletedAt = ""
	}
}

// AddTask appends a new task with an auto-incremented ID and returns it.
func (b *Board) AddTask(title, status, priority, description string, tags []string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, fmt.Errorf("task title cannot be empty")
	}
	if len(b.Columns) == 0 {
		return Task{}, fmt.Errorf("board has no columns defined")
	}
	if !b.HasColumn(status) {
		status = b.Columns[0].ID
	}
	cleanTags := make([]string, 0, len(tags))
	for _, tg := range tags {
		tg = strings.TrimSpace(tg)
		if tg != "" {
			cleanTags = append(cleanTags, tg)
		}
	}

	now := nowISO()
	t := Task{
		ID:          fmt.Sprintf("%s-%d", b.Project.Prefix, b.Project.NextID),
		Title:       title,
		Priority:    NormalizePriority(priority),
		Tags:        cleanTags,
		Created:     now,
		Updated:     now,
		Description: strings.TrimSpace(description),
		AgentNotes:  "",
	}
	applyStatusTransition(&t, status, now)
	b.Project.NextID++
	b.Tasks = append(b.Tasks, t)
	return t, nil
}

// AddTaskWithRaw appends a new task including the verbatim original human capture input.
func (b *Board) AddTaskWithRaw(title, status, priority, description, rawInput string, tags []string) (Task, error) {
	t, err := b.AddTask(title, status, priority, description, tags)
	if err != nil {
		return Task{}, err
	}
	trimmedRaw := strings.TrimSpace(rawInput)
	if trimmedRaw != "" {
		b.Tasks[len(b.Tasks)-1].RawInput = trimmedRaw
		t.RawInput = trimmedRaw
	}
	return t, nil
}

// UpdateTask applies partial updates to the task matching id.
func (b *Board) UpdateTask(id string, patch TaskPatch) (Task, error) {
	for i := range b.Tasks {
		if strings.EqualFold(b.Tasks[i].ID, id) {
			t := &b.Tasks[i]
			if patch.Title != nil {
				title := strings.TrimSpace(*patch.Title)
				if title == "" {
					return Task{}, fmt.Errorf("task title cannot be empty")
				}
				t.Title = title
			}
			if patch.Status != nil {
				if !b.HasColumn(*patch.Status) {
					return Task{}, fmt.Errorf("unknown column status %q", *patch.Status)
				}
				applyStatusTransition(t, *patch.Status, nowISO())
			}
			if patch.Priority != nil {
				t.Priority = NormalizePriority(*patch.Priority)
			}
			if patch.Pinned != nil {
				if t.Status != "done" {
					t.Pinned = *patch.Pinned
				} else {
					t.Pinned = false
				}
			}
			if patch.HasTags {
				clean := make([]string, 0, len(patch.Tags))
				for _, tg := range patch.Tags {
					tg = strings.TrimSpace(tg)
					if tg != "" {
						clean = append(clean, tg)
					}
				}
				t.Tags = clean
			}
			if patch.Description != nil {
				t.Description = strings.TrimSpace(*patch.Description)
			}
			if patch.RawInput != nil {
				t.RawInput = strings.TrimSpace(*patch.RawInput)
			}
			if patch.AgentNotes != nil {
				t.AgentNotes = strings.TrimSpace(*patch.AgentNotes)
			}
			t.Updated = nowISO()
			return *t, nil
		}
	}
	return Task{}, fmt.Errorf("task %q not found", id)
}

// MoveTask changes a task's status (and optionally reorders it within the target column)
// and optionally appends a note to AgentNotes.
func (b *Board) MoveTask(id, targetStatus string, targetIndex int, appendNote string) (Task, error) {
	if !b.HasColumn(targetStatus) {
		return Task{}, fmt.Errorf("unknown column status %q", targetStatus)
	}

	foundIdx := -1
	for i := range b.Tasks {
		if strings.EqualFold(b.Tasks[i].ID, id) {
			foundIdx = i
			break
		}
	}
	if foundIdx == -1 {
		return Task{}, fmt.Errorf("task %q not found", id)
	}

	task := b.Tasks[foundIdx]
	now := nowISO()
	task.Updated = now
	applyStatusTransition(&task, targetStatus, now)

	if note := strings.TrimSpace(appendNote); note != "" {
		if strings.TrimSpace(task.AgentNotes) == "" {
			task.AgentNotes = note
		} else {
			task.AgentNotes = strings.TrimRight(task.AgentNotes, "\n") + "\n" + note
		}
	}

	// Remove task from its old position in-place
	copy(b.Tasks[foundIdx:], b.Tasks[foundIdx+1:])
	n := len(b.Tasks) - 1

	// Determine insertion index within the remaining n tasks
	insertAt := n
	if targetIndex >= 0 {
		colPos := 0
		for i := 0; i < n; i++ {
			if b.Tasks[i].Status == targetStatus {
				if colPos == targetIndex {
					insertAt = i
					break
				}
				colPos++
			}
		}
	}

	copy(b.Tasks[insertAt+1:], b.Tasks[insertAt:n])
	b.Tasks[insertAt] = task

	return task, nil
}

// DeleteTask removes the task matching id.
func (b *Board) DeleteTask(id string) error {
	for i := range b.Tasks {
		if strings.EqualFold(b.Tasks[i].ID, id) {
			b.Tasks = append(b.Tasks[:i], b.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %q not found", id)
}

// TogglePin toggles whether an uncompleted task is pinned to the top "Selected Next"
// queue so coding agents and the user immediately see it as the next work item.
func (b *Board) TogglePin(id string) (Task, error) {
	for i := range b.Tasks {
		if strings.EqualFold(b.Tasks[i].ID, id) {
			t := &b.Tasks[i]
			if t.Status == "done" {
				t.Pinned = false
			} else {
				t.Pinned = !t.Pinned
			}
			t.Updated = nowISO()
			return *t, nil
		}
	}
	return Task{}, fmt.Errorf("task %q not found", id)
}

// NextReadyTask returns the highest-priority pinned uncompleted task first
// (the user's explicit "Selected Next" queue), then falls back to the highest-priority
// task in "ready" (and finally "backlog").
func (b *Board) NextReadyTask() (*Task, bool) {
	var bestPinned *Task
	for i := range b.Tasks {
		t := &b.Tasks[i]
		if t.Status == "done" || !t.Pinned {
			continue
		}
		if bestPinned == nil || PriorityRank(t.Priority) > PriorityRank(bestPinned.Priority) {
			bestPinned = t
		}
	}
	if bestPinned != nil {
		cp := *bestPinned
		return &cp, true
	}

	pickBest := func(status string) *Task {
		var best *Task
		for i := range b.Tasks {
			t := &b.Tasks[i]
			if t.Status != status {
				continue
			}
			if best == nil || PriorityRank(t.Priority) > PriorityRank(best.Priority) {
				best = t
			}
		}
		return best
	}

	if t := pickBest("ready"); t != nil {
		cp := *t
		return &cp, true
	}
	if t := pickBest("backlog"); t != nil {
		cp := *t
		return &cp, true
	}
	return nil, false
}

// AddNote appends a new general/long-term note to the project board.
func (b *Board) AddNote(text string) (Note, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Note{}, fmt.Errorf("note text cannot be empty")
	}
	now := nowISO()
	maxNum := 0
	for _, n := range b.Notes {
		if num := extractIDNumber(n.ID); num > maxNum {
			maxNum = num
		}
	}
	note := Note{
		ID:      fmt.Sprintf("note-%d", maxNum+1),
		Text:    trimmed,
		Created: now,
		Updated: now,
	}
	b.Notes = append(b.Notes, note)
	return note, nil
}

// UpdateNote updates the text of an existing project note.
func (b *Board) UpdateNote(noteID, text string) (Note, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Note{}, fmt.Errorf("note text cannot be empty")
	}
	for i := range b.Notes {
		if b.Notes[i].ID == noteID {
			b.Notes[i].Text = trimmed
			b.Notes[i].Updated = nowISO()
			return b.Notes[i], nil
		}
	}
	return Note{}, fmt.Errorf("note %q not found", noteID)
}

// DeleteNote removes a project note by ID.
func (b *Board) DeleteNote(noteID string) error {
	for i := range b.Notes {
		if b.Notes[i].ID == noteID {
			b.Notes = append(b.Notes[:i], b.Notes[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("note %q not found", noteID)
}
