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
	logger := New(&out)

	logger.Info("started", map[string]any{"address": ":8080"})
	logger.Error("request failed", errors.New("disk unavailable"), map[string]any{"id": int64(7)})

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

func TestStdlibErrorLoggerForwardsAtErrorLevel(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	logger := New(&out)

	logger.StdlibErrorLogger().Print("server diagnostic")

	var entry map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &entry))
	require.Equal(t, "error", entry["level"])
	require.Equal(t, "server diagnostic", entry["message"])
}
