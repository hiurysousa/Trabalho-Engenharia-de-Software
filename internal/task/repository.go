package task

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Repository defines persistence operations for tasks.
type Repository interface {
	Save(t Task) error
	FindByID(id uuid.UUID) (Task, error)
	List() []Task
}

// InMemoryRepository stores tasks safely in memory for concurrent access.
type InMemoryRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]Task
}

// NewInMemoryRepository initializes an empty in-memory task repository.
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		items: make(map[uuid.UUID]Task),
	}
}

// Save inserts or updates a task in the repository.
func (r *InMemoryRepository) Save(t Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[t.ID] = t
	return nil
}

// FindByID retrieves a task by its unique identifier.
func (r *InMemoryRepository) FindByID(id uuid.UUID) (Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.items[id]
	if !ok {
		return Task{}, fmt.Errorf("%w: %s", ErrTaskNotFound, id)
	}

	return t, nil
}

// List returns all tasks ordered by creation timestamp.
func (r *InMemoryRepository) List() []Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Task, 0, len(r.items))
	for _, t := range r.items {
		result = append(result, t)
	}

	slices.SortFunc(result, func(a, b Task) int {
		return cmp.Or(
			a.CreatedAt.Compare(b.CreatedAt),
			strings.Compare(a.Title, b.Title),
		)
	})

	return result
}

// Service coordinates domain operations over a Repository.
type Service struct {
	repo  Repository
	clock func() time.Time
}

// NewService creates a Service backed by the provided Repository.
func NewService(repo Repository) *Service {
	return &Service{
		repo:  repo,
		clock: time.Now,
	}
}

// Create validates and persists a new task.
func (s *Service) Create(title string, priority Priority) (Task, error) {
	t, err := New(title, priority, s.clock())
	if err != nil {
		return Task{}, fmt.Errorf("creating task: %w", err)
	}

	if err := s.repo.Save(t); err != nil {
		return Task{}, fmt.Errorf("saving task: %w", err)
	}

	return t, nil
}

// Complete marks an existing task as done and persists the update.
func (s *Service) Complete(id uuid.UUID) (Task, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return Task{}, fmt.Errorf("finding task to complete: %w", err)
	}

	if err := t.Complete(s.clock()); err != nil {
		return Task{}, fmt.Errorf("completing task %s: %w", id, err)
	}

	if err := s.repo.Save(t); err != nil {
		return Task{}, fmt.Errorf("persisting completed task: %w", err)
	}

	return t, nil
}

// List returns all tasks currently stored.
func (s *Service) List() []Task {
	return s.repo.List()
}
