package providercatalog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image/png"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errLogoNotFound = validation.NotFound("provider logo not found", i18n.ErrorsNotFound)

// A bad optional image must not prevent setup. Bound dimensions before decoding.
func logoHash(data []byte) string {
	if len(data) == 0 || len(data) > 16<<10 {
		return ""
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 256 || cfg.Height > 256 {
		return ""
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return ""
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

// Logo serves the last complete catalog without a discovery RPC per image.
// Another replica may have handled the catalog request, so warm a cold cache once.
func (m *Module) Logo(ctx context.Context, hash string) ([]byte, error) {
	logos := m.logos.Load()
	if logos == nil {
		if _, err := m.Entries(ctx); err != nil {
			return nil, err
		}
		logos = m.logos.Load()
	}
	data := (*logos)[hash]
	if data == nil {
		return nil, errLogoNotFound
	}
	return data, nil
}
