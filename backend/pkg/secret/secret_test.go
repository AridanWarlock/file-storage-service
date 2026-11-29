package secret

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseFindsSecretFieldsByTheirEnvTags(t *testing.T) {
	t.Parallel()
	type service struct {
		Token Secret `env:"TOKEN,required"`
	}
	type config struct {
		Service service `envPrefix:"SERVICE_"`
		Key     Secret  `env:"KEY,required"`
		Address string  `env:"ADDRESS"`
	}
	path := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(path, []byte("from-file\n"), 0o600))
	environment := map[string]string{
		"SERVICE_TOKEN_FILE": path,
		"KEY":                "file:literal",
		"KEY_FILE":           path + ".missing",
		"ADDRESS_FILE":       path,
	}

	got, err := Parse[config](environment)
	require.NoError(t, err)
	require.Equal(t, Secret("from-file"), got.Service.Token)
	require.Equal(t, Secret("file:literal"), got.Key)
	require.Empty(t, got.Address)
	require.NotContains(t, environment, "SERVICE_TOKEN")
	require.Equal(t, "file:literal", environment["KEY"])
}
