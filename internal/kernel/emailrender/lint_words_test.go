package emailrender_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

func TestAFindingIsWordedInTheReadersLanguage(t *testing.T) {
	finding := emailrender.Finding{Code: emailrender.CodeMissingAlt, Message: "this image has no alt attribute"}

	assert.Equal(t, "this image has no alt attribute", finding.MessageIn(i18n.English))
	assert.Equal(t, "у этого изображения нет атрибута alt", finding.MessageIn(i18n.Russian))
}
