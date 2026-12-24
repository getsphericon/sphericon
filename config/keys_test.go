package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// keysDir points the process at an empty directory of keys, with neither key in the environment.
func keysDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("SPHERICON_KEYS_DIR", dir)
	unset(t, "SPHERICON_ENCRYPTION_KEY")
	t.Setenv("SPHERICON_JWT_SECRET", "") // as a compose file passes a variable nobody set
	return dir
}

func TestMadeKeysAreReadByEveryLaterLoad(t *testing.T) {
	dir := keysDir(t)
	missing, err := config.MissingKeys()
	require.NoError(t, err)
	require.Equal(t, []string{"SPHERICON_ENCRYPTION_KEY", "SPHERICON_JWT_SECRET"}, missing)
	_, err = config.Load(config.EnvTest)
	require.ErrorContains(t, err, "SPHERICON_ENCRYPTION_KEY", "nothing runs without the keys")

	require.NoError(t, config.MakeKeys())

	first, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	_, err = secrets.NewCipher(first.EncryptionKey)
	require.NoError(t, err)
	require.Regexp(t, "^[0-9a-f]{64}$", first.JWTSecret)
	require.NoError(t, config.MakeKeys(), "there is nothing left to make")
	second, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, first.EncryptionKey, second.EncryptionKey)
	require.Equal(t, first.JWTSecret, second.JWTSecret)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := lo.Map(entries, func(entry os.DirEntry, _ int) string { return entry.Name() })
	require.Equal(t, []string{"encryption-key", "jwt-secret"}, names, "no draft is left beside the keys")
	for _, name := range names {
		info, err := os.Stat(filepath.Join(dir, name))
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o600), info.Mode().Perm(), name)
	}
}

func TestAKeyInTheEnvironmentWinsOverItsFile(t *testing.T) {
	keysDir(t)
	require.NoError(t, config.MakeKeys())
	given, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	t.Setenv("SPHERICON_ENCRYPTION_KEY", given)

	cfg, err := config.Load(config.EnvTest)

	require.NoError(t, err)
	require.Equal(t, given, cfg.EncryptionKey)
}

func TestNoKeyIsMadeForAVariableThatIsSet(t *testing.T) {
	dir := keysDir(t)
	t.Setenv("SPHERICON_JWT_SECRET", "given")

	require.NoError(t, config.MakeKeys())

	require.FileExists(t, filepath.Join(dir, "encryption-key"))
	require.NoFileExists(t, filepath.Join(dir, "jwt-secret"))
}

func TestWithoutADirectoryNoKeyIsMissing(t *testing.T) {
	keysDir(t)
	unset(t, "SPHERICON_KEYS_DIR")

	missing, err := config.MissingKeys()

	require.NoError(t, err)
	require.Empty(t, missing, "Load refuses instead")
}

// An empty file is what a full disk or an interrupted copy leaves: a new key in its place could be
// the second one of a database.
func TestAnEmptyKeyFileStopsTheStart(t *testing.T) {
	dir := keysDir(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "encryption-key"), []byte("\n"), 0o600))

	_, missingErr := config.MissingKeys()
	_, loadErr := config.Load(config.EnvTest)

	require.ErrorContains(t, missingErr, "is empty")
	require.ErrorContains(t, loadErr, "is empty")
}

func TestKeysAreThoseTheProcessRunsOn(t *testing.T) {
	keysDir(t)
	_, err := config.Keys()
	require.ErrorContains(t, err, "SPHERICON_ENCRYPTION_KEY is not set")
	t.Setenv("SPHERICON_JWT_SECRET", "given")
	require.NoError(t, config.MakeKeys())
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)

	keys, err := config.Keys()

	require.NoError(t, err)
	require.Equal(t, []config.Key{
		{Variable: "SPHERICON_ENCRYPTION_KEY", Value: cfg.EncryptionKey},
		{Variable: "SPHERICON_JWT_SECRET", Value: "given"},
	}, keys)
	require.Contains(t, config.SecretValues(), cfg.EncryptionKey, "the doctor redacts a key of a file too")
}
