// Command app demonstrates a small Go CLI organized across standard library,
// third-party dependencies, and internal packages.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/google/uuid"

	"github.com/hiurysousa/Trabalho-Engenharia-de-Software/internal/task"
)

func main() {
	if err := run(os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(out io.Writer) error {
	repo := task.NewInMemoryRepository()
	service := task.NewService(repo)

	samples := []struct {
		title    string
		priority task.Priority
	}{
		{title: "Configurar Go Modules (dependências)", priority: task.PriorityHigh},
		{title: "Configurar gofumpt e gci (formatação e imports)", priority: task.PriorityHigh},
		{title: "Configurar golangci-lint (análise estática)", priority: task.PriorityMedium},
		{title: "Configurar Lefthook (proteção de commits)", priority: task.PriorityLow},
	}

	var firstID uuid.UUID

	for i, sample := range samples {
		created, err := service.Create(sample.title, sample.priority)
		if err != nil {
			return fmt.Errorf("creating sample task %q: %w", sample.title, err)
		}
		if i == 0 {
			firstID = created.ID
		}
	}

	if _, err := service.Complete(firstID); err != nil {
		return fmt.Errorf("completing initial task: %w", err)
	}

	if _, err := fmt.Fprintf(out, "Backlog do projeto (sessão %s):\n", uuid.NewString()[:8]); err != nil {
		return fmt.Errorf("writing header: %w", err)
	}

	for _, item := range service.List() {
		if _, err := fmt.Fprintln(out, " -", item.Summary()); err != nil {
			return fmt.Errorf("writing task summary: %w", err)
		}
	}

	return nil
}
