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

	parsePassword := func(values map[string]string) (Config, error) {
		values["POSTGRES_DB"] = "test_database"
		values["POSTGRES_USER"] = "test_user"
		return parse(values)
	}

	cfg, err := parsePassword(map[string]string{
		"POSTGRES_PASSWORD_FILE": path,
	})
	require.NoError(t, err)
	require.Equal(t, secret.Secret("file-password"), cfg.Postgres.Password)

	cfg, err = parsePassword(map[string]string{
		"POSTGRES_PASSWORD":      "file:literal-$PASSWORD",
		"POSTGRES_PASSWORD_FILE": path + ".missing",
	})
	require.NoError(t, err)
	require.Equal(t, secret.Secret("file:literal-$PASSWORD"), cfg.Postgres.Password)

	_, err = parsePassword(map[string]string{
		"POSTGRES_PASSWORD":      "",
		"POSTGRES_PASSWORD_FILE": path,
	})
	require.ErrorContains(t, err, "secret is empty")
	_, err = parsePassword(map[string]string{"POSTGRES_PASSWORD_FILE": path + ".missing"})
	require.ErrorContains(t, err, "read secret file")
}

func TestPostgresReadsDatabaseAndUserFromSecrets(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	database := filepath.Join(dir, "database")
	user := filepath.Join(dir, "user")
	require.NoError(t, os.WriteFile(database, []byte("test_database\n"), 0o600))
	require.NoError(t, os.WriteFile(user, []byte("test_user\n"), 0o600))

	cfg, err := parse(map[string]string{
		"POSTGRES_DB_FILE":   database,
		"POSTGRES_USER_FILE": user,
		"POSTGRES_PASSWORD":  "test-password",
	})
	require.NoError(t, err)
	require.Equal(t, secret.Secret("test_database"), cfg.Postgres.Database)
	require.Equal(t, secret.Secret("test_user"), cfg.Postgres.User)
}
