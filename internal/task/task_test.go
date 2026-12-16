package task_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hiurysousa/Trabalho-Engenharia-de-Software/internal/task"
)

func TestNewTaskValidation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 15, 21, 0, 0, 0, time.UTC)

	t.Run("creates valid task trimming spaces", func(t *testing.T) {
		t.Parallel()

		item, err := task.New("  Configurar golangci-lint  ", task.PriorityHigh, now)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, item.ID)
		assert.Equal(t, "Configurar golangci-lint", item.Title)
		assert.Equal(t, task.PriorityHigh, item.Priority)
		assert.Equal(t, task.StatusPending, item.Status)
		assert.Nil(t, item.CompletedAt)
	})

	t.Run("rejects empty title", func(t *testing.T) {
		t.Parallel()

		_, err := task.New("   ", task.PriorityMedium, now)
		require.ErrorIs(t, err, task.ErrEmptyTitle)
	})

	t.Run("rejects invalid priority", func(t *testing.T) {
		t.Parallel()

		_, err := task.New("Escrever README", task.Priority("urgent"), now)
		require.ErrorIs(t, err, task.ErrInvalidPriority)
	})
}

func TestServiceWorkflow(t *testing.T) {
	t.Parallel()

	repo := task.NewInMemoryRepository()
	svc := task.NewService(repo)

	created, err := svc.Create("Configurar Lefthook", task.PriorityHigh)
	require.NoError(t, err)

	completed, err := svc.Complete(created.ID)
	require.NoError(t, err)
	assert.Equal(t, task.StatusDone, completed.Status)
	assert.NotNil(t, completed.CompletedAt)

	_, err = svc.Complete(created.ID)
	require.ErrorIs(t, err, task.ErrAlreadyDone)

	_, err = svc.Complete(uuid.New())
	require.ErrorIs(t, err, task.ErrTaskNotFound)

	items := svc.List()
	require.Len(t, items, 1)
	assert.Contains(t, items[0].Summary(), "Configurar Lefthook")
}
