package main

import (
	"fmt"
	"strings"

	"github.com/Daniel-A-C/kingfisher/internal/board"
)

// CreateTask adds a new task to the specified project board and saves atomically.
func (a *App) CreateTask(projectPath, title, status, priority, description string, tags []string) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if _, err := b.AddTask(title, status, priority, description, tags); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// UpdateTask modifies an existing task and saves atomically.
func (a *App) UpdateTask(projectPath, taskID string, patch board.TaskPatch) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if _, err := b.UpdateTask(taskID, patch); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// MoveTask moves a task across columns or reorders it within a column.
func (a *App) MoveTask(projectPath, taskID, targetStatus string, targetIndex int) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if _, err := b.MoveTask(taskID, targetStatus, targetIndex, ""); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// TogglePinTask pins or unpins an open task so it rises to the top "Selected Next" queue.
func (a *App) TogglePinTask(projectPath, taskID string) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if _, err := b.TogglePin(taskID); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// DeleteTask deletes a task from the project board.
func (a *App) DeleteTask(projectPath, taskID string) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if err := b.DeleteTask(taskID); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// AddNote appends a general note to an open project board.
func (a *App) AddNote(projectPath, text string) (*board.Board, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("note text cannot be empty")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if _, err := b.AddNote(text); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// UpdateNote edits an existing general note on an open project board.
func (a *App) UpdateNote(projectPath, noteID, text string) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if _, err := b.UpdateNote(noteID, text); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}

// DeleteNote removes a general note from an open project board.
func (a *App) DeleteNote(projectPath, noteID string) (*board.Board, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[projectPath]
	if !ok {
		return nil, fmt.Errorf("project not loaded: %s", projectPath)
	}
	if err := b.DeleteNote(noteID); err != nil {
		return nil, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return nil, err
	}
	return b.Clone(), nil
}
