// Package task implements a lightweight task management domain used to
// demonstrate dependency management, formatting, linting, and commit hooks in Go.
package task

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Domain sentinel errors returned by task operations.
var (
	ErrEmptyTitle      = errors.New("task title cannot be empty")
	ErrInvalidPriority = errors.New("invalid task priority")
	ErrTaskNotFound    = errors.New("task not found")
	ErrAlreadyDone     = errors.New("task is already completed")
)

// Priority represents the urgency level of a task.
type Priority string

// Supported task priorities.
const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

// IsValid reports whether p is a recognized task priority.
func (p Priority) IsValid() bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	default:
		return false
	}
}

// Status represents the lifecycle state of a task.
type Status string

// Supported task statuses.
const (
	StatusPending Status = "pending"
	StatusDone    Status = "done"
)

// Task models a single work item tracked by the application.
type Task struct {
	ID          uuid.UUID
	Title       string
	Priority    Priority
	Status      Status
	CreatedAt   time.Time
	CompletedAt *time.Time
}

// New creates a validated Task with a freshly generated UUIDv4 identifier.
func New(title string, priority Priority, now time.Time) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrEmptyTitle
	}
	if !priority.IsValid() {
		return Task{}, fmt.Errorf("%w: %q", ErrInvalidPriority, priority)
	}

	return Task{
		ID:        uuid.New(),
		Title:     trimmed,
		Priority:  priority,
		Status:    StatusPending,
		CreatedAt: now.UTC(),
	}, nil
}

// Complete marks a pending task as finished.
func (t *Task) Complete(now time.Time) error {
	if t.Status == StatusDone {
		return ErrAlreadyDone
	}

	completedAt := now.UTC()
	t.Status = StatusDone
	t.CompletedAt = &completedAt

	return nil
}

// Summary returns a concise, human-readable representation of the task.
func (t Task) Summary() string {
	return fmt.Sprintf("[%s] (%s) %s - %s", t.Status, t.Priority, t.Title, t.ID.String()[:8])
}
