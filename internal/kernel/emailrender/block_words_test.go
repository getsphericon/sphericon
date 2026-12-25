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

	assert.Regexp(t, `\p{Cyrillic}`, block.Reasons().In(i18n.Russian))
	assert.NotRegexp(t, `\p{Cyrillic}`, block.Reasons().In(i18n.English))
	assert.Contains(t, validation.MessageIn(i18n.Russian, markup), "html: <div> так и не закрыт")
	assert.Contains(t, validation.MessageIn(i18n.English, markup), "html: <div> is never closed")
}
