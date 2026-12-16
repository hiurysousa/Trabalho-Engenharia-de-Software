// Command commitmsg validates that a Git commit message adheres to the
// Conventional Commits specification (https://www.conventionalcommits.org/).
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	conventionalCommitPattern = regexp.MustCompile(
		`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9._/-]+\))?(!)?: .{3,}$`,
	)
	errInvalidCommitMessage = errors.New("mensagem de commit fora do padrão Conventional Commits")
)

func main() {
	if len(os.Args) < 2 {
		_, _ = fmt.Fprintln(os.Stderr, "uso: commitmsg <caminho-do-arquivo-de-mensagem>")
		os.Exit(1)
	}

	msgPath := filepath.Clean(os.Args[1])
	raw, err := os.ReadFile(msgPath) //nolint:gosec // G703: caminho fornecido diretamente pelo hook commit-msg do Git
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "erro ao ler mensagem de commit: %v\n", err)
		os.Exit(1)
	}

	if err := validateCommitMessage(string(raw)); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "\n[BLOQUEADO] %v\n\n", err)
		_, _ = fmt.Fprintln(os.Stderr, "Formato esperado: <tipo>(<escopo opcional>): <descrição>")
		_, _ = fmt.Fprintln(os.Stderr, "Tipos aceitos: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert")
		_, _ = fmt.Fprintln(os.Stderr, "Exemplo válido: feat(task): adicionar validação de prioridade")
		os.Exit(1)
	}
}

func validateCommitMessage(content string) error {
	header := extractHeader(content)
	if header == "" {
		return fmt.Errorf("%w: mensagem vazia", errInvalidCommitMessage)
	}

	if strings.HasPrefix(header, "Merge ") || strings.HasPrefix(header, "Revert ") {
		return nil
	}

	if !conventionalCommitPattern.MatchString(header) {
		return fmt.Errorf("%w: %q", errInvalidCommitMessage, header)
	}

	return nil
}

func extractHeader(content string) string {
	for line := range strings.SplitSeq(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return trimmed
	}
	return ""
}
