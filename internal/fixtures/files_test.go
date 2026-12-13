package fixtures_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// storedFile is what a test's storage holds under the key of the fixture Image id: the file's
// bytes, its size and its type as stored, and the row's.
type storedFile struct {
	data       []byte
	size, rows int64
	typ, row   string
}

func storedFileOf(t *testing.T, env *testhelper.TestEnv, id int64) storedFile {
	t.Helper()
	img := env.Unscoped.Image.GetX(t.Context(), id)
	file, err := testhelper.Module[*images.Module](env).Open(t.Context(), img.Key)
	require.NoError(t, err, img.Key)
	defer cleanup.Close(file.Body, "the fixture file")
	data, err := io.ReadAll(file.Body)
	require.NoError(t, err)
	return storedFile{data: data, size: file.Size, rows: img.Size, typ: file.Type, row: "image/" + string(img.Type)}
}

// committedFile is the file of the fixture Image key in the repository.
func committedFile(t *testing.T, key string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "images", key))
	require.NoError(t, err)
	return data
}

// A fixture Image's file is in a test's storage, as an upload leaves it: its bytes are the
// committed file, and its size and its type are the row's.
func TestAFixtureImagesFileIsStored(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		key string
		id  int64
	}{
		"Acme's logo":       {fixtures.ImageAcmeLogoKey, fixtures.ImageAcmeLogoID},
		"Globex's logo":     {fixtures.ImageGlobexLogoKey, fixtures.ImageGlobexLogoID},
		"Umbrella's banner": {fixtures.ImageUmbrellaBannerKey, fixtures.ImageUmbrellaBannerID},
	} {
		t.Run(name, func(t *testing.T) {
			file := committedFile(t, tc.key)

			stored := storedFileOf(t, env, tc.id)

			assert.Equal(t, file, stored.data)
			assert.Equal(t, stored.rows, stored.size)
			assert.Equal(t, stored.row, stored.typ)
		})
	}
}
