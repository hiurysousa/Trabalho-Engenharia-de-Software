package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunOutputsTaskSummary(t *testing.T) {
	t.Parallel()

	output, err := run()
	require.NoError(t, err)

	assert.Contains(t, output, "Sessão ")
	assert.Contains(t, output, "[done] (high) Apresentar trabalho de Go")
}
