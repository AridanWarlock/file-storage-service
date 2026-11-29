package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"filestorage/pkg/secret"
)

func TestPostgresPasswordSources(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "password")
	require.NoError(t, os.WriteFile(path, []byte("file-password\r\n"), 0o600))

	cfg, err := parse(map[string]string{
		"POSTGRES_PASSWORD_FILE": path,
	})
	require.NoError(t, err)
	require.Equal(t, secret.Secret("file-password"), cfg.Postgres.Password)

	cfg, err = parse(map[string]string{
		"POSTGRES_PASSWORD":      "file:literal-$PASSWORD",
		"POSTGRES_PASSWORD_FILE": path + ".missing",
	})
	require.NoError(t, err)
	require.Equal(t, secret.Secret("file:literal-$PASSWORD"), cfg.Postgres.Password)

	_, err = parse(map[string]string{
		"POSTGRES_PASSWORD":      "",
		"POSTGRES_PASSWORD_FILE": path,
	})
	require.ErrorContains(t, err, "secret is empty")
	_, err = parse(map[string]string{"POSTGRES_PASSWORD_FILE": path + ".missing"})
	require.ErrorContains(t, err, "read secret file")
}
