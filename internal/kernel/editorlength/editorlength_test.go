package editorlength_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/editorlength"
)

func TestTheLengthIsInUTF16CodeUnits(t *testing.T) {
	assert.Equal(t, 2, editorlength.Of("😀"), "a character beyond the BMP counts two")
	assert.Equal(t, 4, editorlength.Of("<b>x"))
	assert.Equal(t, 6, editorlength.Of("Привет"))
	assert.Equal(t, 0, editorlength.Of(""))
}
