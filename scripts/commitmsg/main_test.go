package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateCommitMessage(t *testing.T) {
	t.Parallel()

	validCases := []string{
		"feat: adicionar gerenciamento de tarefas",
		"fix(task): corrigir validação de título vazio",
		"docs(readme): documentar justificativas técnicas",
		"refactor!: alterar assinatura do serviço",
		"Merge branch 'main' into feat/lint",
	}

	for _, msg := range validCases {
		t.Run("valid_"+msg, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, validateCommitMessage(msg))
		})
	}

	invalidCases := []string{
		"",
		"atualizei coisas",
		"WIP",
		"feature: tipo inválido",
		"feat: ab",
	}

	for _, msg := range invalidCases {
		t.Run("invalid_"+msg, func(t *testing.T) {
			t.Parallel()
			require.Error(t, validateCommitMessage(msg))
		})
	}
}
