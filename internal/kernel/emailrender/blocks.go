package emailrender

import (
	"errors"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
)

// RenderBlocks renders an email's document (ADR 0218), BlockNote's Block[], with its style and
// preview text to the body a save stores. A document or a style emailblocks refuses is
// ErrInvalidContent with every violation's path and reason; nothing is repaired (ADR 0040).
func RenderBlocks(doc []byte, style emailblocks.Style, previewText string) (string, error) {
	body, err := emailblocks.Render(doc, style, previewText)
	if errors.Is(err, emailblocks.ErrInvalid) {
		return "", ErrInvalidContent.With(err.Error())
	}
	return body, err
}
