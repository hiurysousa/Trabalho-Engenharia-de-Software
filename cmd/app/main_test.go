package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunOutputsBacklog(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	err := run(&buf)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Backlog do projeto")
	assert.Contains(t, output, "[done] (high) Configurar Go Modules")
	assert.Contains(t, output, "[pending] (low) Configurar Lefthook")
}
