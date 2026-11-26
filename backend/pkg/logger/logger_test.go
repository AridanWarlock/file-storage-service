package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoggerWritesStructuredJSON(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	logger := NewWriter(&out)

	logger.Info().Str("address", ":8080").Msg("started")
	logger.Error().Err(errors.New("disk unavailable")).Int64("id", 7).Msg("request failed")

	decoder := json.NewDecoder(&out)
	var info map[string]any
	require.NoError(t, decoder.Decode(&info))
	require.Equal(t, "info", info["level"])
	require.Equal(t, "started", info["message"])
	require.Equal(t, ":8080", info["address"])
	require.NotEmpty(t, info["time"])

	var failure map[string]any
	require.NoError(t, decoder.Decode(&failure))
	require.Equal(t, "error", failure["level"])
	require.Equal(t, "request failed", failure["message"])
	require.Equal(t, "disk unavailable", failure["error"])
	require.Equal(t, float64(7), failure["id"])
}
