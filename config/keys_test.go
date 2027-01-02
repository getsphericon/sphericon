package config_test

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// dataDir points the process at a data directory that does not exist yet, with neither key in the
// environment, and returns the directory of its keys.
func dataDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	t.Setenv("SPHERICON_DATA_DIR", dir)
	unset(t, "SPHERICON_ENCRYPTION_KEY")
	t.Setenv("SPHERICON_JWT_SECRET", "") // as a compose file passes a variable nobody set
	return filepath.Join(dir, "keys")
}

func TestMadeKeysAreReadByEveryLaterLoad(t *testing.T) {
	dir := dataDir(t)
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
	dataDir(t)
	require.NoError(t, config.MakeKeys())
	given, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	t.Setenv("SPHERICON_ENCRYPTION_KEY", given)

	cfg, err := config.Load(config.EnvTest)

	require.NoError(t, err)
	require.Equal(t, given, cfg.EncryptionKey)
}

func TestNoKeyIsMadeForAVariableThatIsSet(t *testing.T) {
	dir := dataDir(t)
	t.Setenv("SPHERICON_JWT_SECRET", "given")

	require.NoError(t, config.MakeKeys())

	require.FileExists(t, filepath.Join(dir, "encryption-key"))
	require.NoFileExists(t, filepath.Join(dir, "jwt-secret"))
}

func TestWithoutADirectoryNoKeyIsMissing(t *testing.T) {
	dataDir(t)
	unset(t, "SPHERICON_DATA_DIR")

	missing, err := config.MissingKeys()

	require.NoError(t, err)
	require.Empty(t, missing, "Load refuses instead")
}

// An empty file is what a full disk or an interrupted copy leaves: a new key in its place could be
// the second one of a database.
func TestAnEmptyKeyFileStopsTheStart(t *testing.T) {
	dir := dataDir(t)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "encryption-key"), []byte("\n"), 0o600))

	_, missingErr := config.MissingKeys()
	_, loadErr := config.Load(config.EnvTest)

	require.ErrorContains(t, missingErr, "is empty")
	require.ErrorContains(t, loadErr, "is empty")
}

func TestKeysAreThoseTheProcessRunsOn(t *testing.T) {
	dataDir(t)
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

func TestADataDirectoryCompletesOnlyWhatIsNotSet(t *testing.T) {
	keys := dataDir(t)
	require.NoError(t, config.MakeKeys())
	unset(t, "SPHERICON_DB_AUTO_MIGRATE")
	t.Setenv("SPHERICON_BLOB_URL", "")

	completed, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.True(t, completed.AutoMigrate)
	blob := url.URL{
		Scheme: "file", Path: filepath.Join(filepath.Dir(keys), "uploads"),
		RawQuery: url.Values{"create_dir": {"true"}, "no_tmp_dir": {"true"}}.Encode(),
	}
	require.Equal(t, blob.String(), completed.BlobURL)

	t.Setenv("SPHERICON_DB_AUTO_MIGRATE", "false")
	t.Setenv("SPHERICON_BLOB_URL", "s3://pictures")
	given, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.False(t, given.AutoMigrate)
	require.Equal(t, "s3://pictures", given.BlobURL)
}

// The working directory of a service is not the one an operator types the path in.
func TestARelativeDataDirectoryGivesAnAbsoluteAddress(t *testing.T) {
	t.Chdir(t.TempDir())
	dataDir(t)
	t.Setenv("SPHERICON_DATA_DIR", "./data")
	t.Setenv("SPHERICON_BLOB_URL", "")
	require.NoError(t, config.MakeKeys())
	here, err := os.Getwd()
	require.NoError(t, err)

	cfg, err := config.Load(config.EnvTest)

	require.NoError(t, err)
	uploads := url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(here, "data", "uploads")), RawQuery: "create_dir=true&no_tmp_dir=true"}
	require.Equal(t, uploads.String(), cfg.BlobURL)
}
