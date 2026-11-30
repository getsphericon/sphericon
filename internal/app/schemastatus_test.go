package app_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/instance/upgrade"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// `migrate --status --json` is what `upgrade` reads from the release it is about to install: the
// database's state and the binary's table of Majors.
func TestWriteStatusJSONCarriesTheStateAndTheTableOfMajors(t *testing.T) {
	url := testhelper.EmptyDBURL(t)

	var out bytes.Buffer
	require.NoError(t, app.WriteSchemaBoundaries(t.Context(), url, &out))

	var b upgrade.Boundaries
	require.NoError(t, json.Unmarshal(out.Bytes(), &b))
	require.Equal(t, 1, b.State.Major, "an empty database reports Major 1 until it is migrated")
	want := lo.Map(db.Majors, func(m db.Major, _ int) upgrade.MajorFloor { return upgrade.MajorFloor{Major: m.Major, Floor: m.Floor} })
	require.Equal(t, want, b.Majors, "the binary's table of Majors, oldest first")
}
