package emailrender_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

func TestARefusedBlockAndRefusedHTMLAreWordedInTheReadersLanguage(t *testing.T) {
	var block *validation.FieldsError
	require.ErrorAs(t, emailrender.DocumentError(emailblocksrender.CheckDocument([]byte(`[{"type":1}]`), "doc")), &block)
	markup := emailrender.Check("subject", "<div>")

	assert.NotEqual(t, block.Reasons().In(i18n.English), block.Reasons().In(i18n.Spanish))
	neverClosed := i18n.TIn(i18n.Spanish, i18n.EmailrenderHtmlNeverClosed, map[string]any{"Tag": "div"})
	assert.Contains(t, validation.MessageIn(i18n.Spanish, markup), neverClosed)
	assert.Contains(t, validation.MessageIn(i18n.English, markup), "html: <div> is never closed")
}
