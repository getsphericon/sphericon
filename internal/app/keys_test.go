package app_test

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// serveOnce runs `sphericon` until it answers or refuses to start, stops it, and returns what Serve
// returned.
func serveOnce(t *testing.T) error {
	t.Helper()
	addr := freeAddr(t)
	_, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	t.Setenv("PORT", port)

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() { ended <- app.Serve(ctx, config.EnvTest) }()
	require.Eventually(t, func() bool {
		return len(ended) > 0 || answers(t, "http://"+addr+"/healthz")
	}, time.Minute, 50*time.Millisecond, "the server neither answers nor refuses to start")
	stop()
	return testhelper.Receive(t, ended, "Serve never returned")
}

func TestAnInstanceMakesItsKeysOnceAndRefusesToReplaceThem(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SPHERICON_DATABASE_URL", testhelper.EmptyDBURL(t))
	t.Setenv("SPHERICON_DB_AUTO_MIGRATE", "")
	t.Setenv("SPHERICON_BLOB_URL", "")
	t.Setenv("SPHERICON_DATA_DIR", dir)
	t.Setenv("SPHERICON_ENCRYPTION_KEY", "")
	t.Setenv("SPHERICON_JWT_SECRET", "")
	t.Setenv("SPHERICON_METRICS_ADDR", "")

	firstStart := serveOnce(t)
	require.NoError(t, firstStart)
	made, err := config.Keys()
	require.NoError(t, err)

	secondStart := serveOnce(t)
	require.NoError(t, secondStart)
	kept, err := config.Keys()
	require.NoError(t, err)
	assert.Equal(t, made, kept)

	require.NoError(t, os.Remove(filepath.Join(dir, "keys", "encryption-key")))
	withoutKey := serveOnce(t)
	require.ErrorIs(t, withoutKey, app.ErrKeysGone)
	require.ErrorContains(t, withoutKey, "SPHERICON_ENCRYPTION_KEY")
	assert.NoFileExists(t, filepath.Join(dir, "keys", "encryption-key"), "no second key is made")
}
