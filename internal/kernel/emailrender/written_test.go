package emailrender_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// An edit renders the body again from every field of the content: those it sets, and the stored
// ones it keeps.
func TestAContentPatchIsLaidOverTheStoredContent(t *testing.T) {
	stored := emailrender.Written{
		Subject: new("Spring sale"), PreviewText: "Starts today", Style: testStyle, Doc: json.RawMessage(`[]`),
	}
	doc := json.RawMessage(`[{"type":"paragraph"}]`)
	edit := emailrender.ContentPatch{Subject: patch.Set("Summer sale"), Doc: patch.Set(doc)}

	written := edit.Over(stored)

	assert.True(t, edit.Changes())
	assert.Equal(t, emailrender.Written{Subject: new("Summer sale"), PreviewText: "Starts today", Style: testStyle, Doc: doc}, written)
}

// A message stored with no subject is rendered again with an empty one, which it is saved with.
func TestAContentPatchGivesAStoredContentWithoutASubjectAnEmptyOne(t *testing.T) {
	style := emailblocks.Style{BackgroundColor: "#000000"}
	edit := emailrender.ContentPatch{Style: patch.Set(style)}

	written := edit.Over(emailrender.Written{PreviewText: "Hello"})

	assert.Equal(t, emailrender.Written{Subject: new(""), PreviewText: "Hello", Style: style}, written)
}

func TestAContentPatchThatKeepsEveryFieldChangesNothing(t *testing.T) {
	edit := emailrender.ContentPatch{Subject: patch.Keep[string](), Doc: patch.Keep[json.RawMessage]()}

	assert.False(t, edit.Changes())
}

func TestBuildReportsDocumentAndStyleViolationsAsFieldRefusals(t *testing.T) {
	style := testStyle
	style.AccentColor = "blue"
	_, err := emailrender.Build(emailrender.Written{Style: style, Doc: []byte(`[{"type":"heading","props":{"level":4}}]`)})
	fields, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok)
	messages := fields.Messages()
	assert.Contains(t, messages, "doc[0].props.level")
	assert.Contains(t, messages, "style.accentColor")
}
