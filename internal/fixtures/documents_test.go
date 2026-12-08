package fixtures_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var update = flag.Bool("update", false, "rewrite the body of every fixture message from the render of its document")

// Fixtures load without the save path, so every email message carries its document and a
// committed body. The body must be what the save renders of its content (ADR 0218): a change of
// the render fails here, and -update rewrites the bodies.
func TestFixtureTemplateBodiesAreTheRenderOfTheirDocuments(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	rows := env.DB.EmailTemplate.Query().AllX(ctx)
	require.NotEmpty(t, rows)

	messages := make([]authored, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, authored{id: row.ID, doc: row.Doc, body: row.Body, written: &emailrender.Written{
			PreviewText: row.PreviewText, Style: row.Style, Doc: row.Doc,
		}})
	}
	rewriteBodies(t, "email_templates.yml", requireBodiesAreRenders(t, "email_templates.yml", messages))
}

func TestFixtureBroadcastBodiesAreTheRenderOfTheirDocuments(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	rows := env.DB.Broadcast.Query().Where(broadcast.ChannelEQ(channels.Email)).AllX(ctx)
	require.NotEmpty(t, rows)

	messages := make([]authored, 0, len(rows))
	for _, row := range rows {
		require.NotNil(t, row.Body, "broadcasts.yml row %d has no body", row.ID)
		require.NotNil(t, row.Style, "broadcasts.yml row %d has no style", row.ID)
		messages = append(messages, authored{id: row.ID, doc: row.Doc, body: *row.Body, written: &emailrender.Written{
			PreviewText: lo.FromPtr(row.PreviewText), Style: *row.Style, Doc: row.Doc,
		}})
	}
	rewriteBodies(t, "broadcasts.yml", requireBodiesAreRenders(t, "broadcasts.yml", messages))
}

// An Automation's email Step keeps its document and body in the version's Steps (ADR 0040 point
// 11), which -update rewrites in place.
func TestFixtureAutomationStepBodiesAreTheRenderOfTheirDocuments(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	messages := emailSteps(env.DB.AutomationVersion.Query().AllX(ctx))
	require.NotEmpty(t, messages)
	rewriteStepBodies(t, requireBodiesAreRenders(t, "automation_versions.yml", messages))
}

// authored is a fixture email message, whatever table it sits in; id is its row's. A message written
// in Email blocks has its content in written (ADR 0218); one written in the editor's former
// document names the editor version that rendered it.
type authored struct {
	id      int64
	doc     json.RawMessage
	version string
	body    string
	written *emailrender.Written
}

// render is the body a save makes of the message's content.
func (m authored) render(t *testing.T, file string) string {
	t.Helper()
	if m.written != nil {
		body, err := emailrender.Build(*m.written)
		require.NoError(t, err, "%s row %d", file, m.id)
		return body
	}
	got, err := emailrender.FromDocument(t.Context(), testhelper.RealRenderer(), nil, m.doc)
	require.NoError(t, err, "%s row %d", file, m.id)
	require.Equal(t, emaildoc.EditorVersion(), m.version, "%s row %d: the fixture names the editor version of the bundle", file, m.id)
	return got.Body
}

// emailSteps are the email Steps of the versions, each under its version's row.
func emailSteps(versions []*ent.AutomationVersion) []authored {
	var out []authored
	for _, v := range versions {
		for _, st := range automationstep.All(v.Steps) {
			if email, ok := st.Payload.(automationstep.Email); ok {
				out = append(out, authored{id: v.ID, doc: email.Doc, body: email.Body, written: &emailrender.Written{
					PreviewText: email.PreviewText, Style: lo.FromPtr(email.Style), Doc: email.Doc,
				}})
			}
		}
	}
	return out
}

// rewrite is a body that is not the render of its message's document, and the render.
type rewrite struct {
	id       int64
	old, new string
}

// requireBodiesAreRenders checks that every message holds a document and that its body is the
// render of its content. With -update it returns the bodies to rewrite instead
// of failing on them.
func requireBodiesAreRenders(t *testing.T, file string, messages []authored) []rewrite {
	t.Helper()
	var rewrites []rewrite
	for _, m := range messages {
		require.NotEmpty(t, m.doc, "%s row %d: an email message is written in the editor (ADR 0040)", file, m.id)
		if got := m.render(t, file); m.body != got {
			rewrites = append(rewrites, rewrite{id: m.id, old: m.body, new: got})
		}
	}
	if !*update {
		ids := map[int64]bool{}
		for _, r := range rewrites {
			ids[r.id] = true
		}
		require.Empty(t, slices.Sorted(maps.Keys(ids)), "these rows of %s have a body that is not the render of its document (rerun with -update)", file)
	}
	return rewrites
}

// rewriteBodies replaces the `body:` line of each named row in the fixture file with the new
// body, as a double-quoted YAML scalar (a JSON string is one).
func rewriteBodies(t *testing.T, file string, rewrites []rewrite) {
	t.Helper()
	if len(rewrites) == 0 {
		return
	}
	path := filepath.Join("..", "..", "fixtures", file)
	src, err := os.ReadFile(path)
	require.NoError(t, err)

	for _, r := range rewrites {
		row := regexp.MustCompile(`(?s)(- id: ` + strconv.FormatInt(r.id, 10) + `\b.*?\n  body: )[^\n]*`)
		require.True(t, row.Match(src), "row %d has no body line in %s", r.id, file)
		body := spelled(jsonString(t, r.new))
		src = row.ReplaceAllFunc(src, func(line []byte) []byte {
			return append(row.FindSubmatch(line)[1], body...)
		})
	}
	require.NoError(t, os.WriteFile(path, src, 0o644))
}

// rewriteStepBodies replaces the body of each email Step in the steps of its version's row. The
// steps are a JSON string inside a single-quoted YAML scalar.
func rewriteStepBodies(t *testing.T, rewrites []rewrite) {
	t.Helper()
	if len(rewrites) == 0 {
		return
	}
	path := filepath.Join("..", "..", "fixtures", "automation_versions.yml")
	src, err := os.ReadFile(path)
	require.NoError(t, err)

	for _, r := range rewrites {
		row := regexp.MustCompile(`(?s)- id: ` + strconv.FormatInt(r.id, 10) + `\b.*?\n  steps: '[^\n]*`)
		found := row.Find(src)
		require.NotNil(t, found, "row %d has no steps line in automation_versions.yml", r.id)
		single := func(s string) []byte { return []byte(spelled(strings.ReplaceAll(s, "'", "''"))) }
		old, next := single(`"body":`+jsonString(t, r.old)), single(`"body":`+jsonString(t, r.new))
		// Two Steps of a row with the same body are both rewritten by the first one's rewrite.
		if !bytes.Contains(found, old) && bytes.Contains(found, next) {
			continue
		}
		require.True(t, bytes.Contains(found, old), "row %d: a Step's body is not spelled as expected", r.id)
		src = bytes.Replace(src, found, bytes.ReplaceAll(found, old, next), 1)
	}
	require.NoError(t, os.WriteFile(path, src, 0o644))
}

func jsonString(t *testing.T, s string) string {
	t.Helper()
	var quoted bytes.Buffer
	enc := json.NewEncoder(&quoted)
	enc.SetEscapeHTML(false)
	require.NoError(t, enc.Encode(s))
	return strings.TrimRight(quoted.String(), "\n")
}

var liquidTag = regexp.MustCompile(`\{\{[^{}]*\}\}`)

// spelled writes each Liquid tag of a fixture value as a template action that prints it, since
// the loader runs every fixture file as a Go template first. The action quotes the tag with
// backticks, which a double-quoted YAML scalar (a rewritten body) holds as they are.
func spelled(s string) string {
	return liquidTag.ReplaceAllStringFunc(s, func(tag string) string {
		return "{{`" + tag + "`}}"
	})
}
