package messaging

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strconv"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// Feedback builds the optional Gmail Feedback-ID for a Provider (ADR 0130).
// A Provider that does not declare support gets neither a header nor inputs.
type Feedback struct {
	sender string
	key    []byte
	mode   string
}

// NewFeedback binds the public SenderId and the Instance secret used for opaque identifiers.
func NewFeedback(sender, secret string) Feedback {
	return Feedback{sender: sender, key: []byte(secret)}
}

// For selects the adapter's policy from the email use schema. A missing or
// unreadable declaration must never stop a send.
func (f Feedback) For(manifest *integrationv1.ProviderManifest) Feedback {
	var schema struct {
		Mode string `json:"x-feedback-id"`
	}
	raw := manifest.GetUseSchemasJson()[integrationv1.Capability_CAPABILITY_EMAIL_SEND.String()]
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		return Feedback{}
	}
	f.mode = schema.Mode
	return f
}

// token separates identifiers even when their database keys coincide. The MAC
// keeps a reader of the header from enumerating sequential keys.
func (f Feedback) token(kind string, id int64) string {
	mac := hmac.New(sha256.New, f.key)
	mac.Write([]byte("feedback-id:" + kind + ":" + strconv.FormatInt(id, 10)))
	return kind[:1] + "_" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:12])
}

var feedbackSender = regexp.MustCompile(`^[a-zA-Z0-9_-]{5,15}$`)

// apply adds provider inputs or returns the header the app signs. A Notice has
// no Workspace. A Test sent via the System sender still has one.
func (f Feedback) apply(origin *Origin, settings map[string]string) string {
	if f.mode != "header" && f.mode != "inputs" {
		return ""
	}
	a, b := "notice", ""
	if origin != nil {
		if origin.WorkspaceID <= 0 || len(f.key) == 0 {
			return ""
		}
		b = f.token("workspace", origin.WorkspaceID)
		switch origin.Surface {
		case messagesurface.Broadcast, messagesurface.Automation:
			if origin.OriginID <= 0 {
				return ""
			}
			a = f.token(string(origin.Surface), origin.OriginID)
		case messagesurface.Confirmation, messagesurface.Preference, messagesurface.Test, messagesurface.Transactional:
			a = string(origin.Surface)
		}
	}
	if f.mode == "inputs" {
		settings["feedbackIdA"] = a
		if b != "" {
			settings["feedbackIdB"] = b
		}
		return ""
	}
	if !feedbackSender.MatchString(f.sender) || f.sender == a || f.sender == b {
		return ""
	}
	return a + ":" + b + "::" + f.sender
}
