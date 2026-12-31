package resources

import (
	"time"

	"github.com/go-faster/jx"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
)

// Inputs maps the collect request bodies onto the modules' inputs: the input direction of the
// contract, so a handler only hands the module what the request says. The extends bind the
// generated option types of this surface to the shared conversions of internal/kernel/convert.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name InputsImpl
// goverter:output:file ./inputs_gen.go
// goverter:matchIgnoreCase
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend identityTokenIn
// goverter:extend nilEmailPtrIn
// goverter:extend nilPhonePtrIn
// goverter:extend nilSubjectIDPtrIn
// goverter:extend timestampPtrIn
type Inputs interface {
	// goverter:map Properties | propertiesIn
	// goverter:map . Bytes | bytesIn
	Event(source collectapi.CollectEventInput) visitors.CollectEventInput

	// goverter:useEmptyOnNil:slice
	Events(source []collectapi.CollectEventInput) []visitors.CollectEventInput

	// goverter:map Traits | traitsIn
	// goverter:map Context TimeZone | browserTimeZoneIn
	// goverter:map Context Locale | browserLocaleIn
	Identify(source *collectapi.CollectIdentifyInput) visitoridentification.Input

	StartLink(source *collectapi.CollectTelegramStartLinkInput) visitoridentification.StartLinkInput

	// goverter:ignore UserAgent
	LinkIdentity(source *collectapi.CollectLinkIdentityInput) visitoridentification.LinkIdentityInput
}

// bytesIn is the size of an Event as JSON; what the client chose of it, its properties, is raw and
// counts as sent.
func bytesIn(source collectapi.CollectEventInput) int {
	e := &jx.Encoder{}
	source.Encode(e)
	return len(e.Bytes())
}

func identityTokenIn(o collectapi.OptNilIdentityToken) string        { return string(o.Or("")) }
func nilEmailPtrIn(o collectapi.OptNilEmailAddress) *string          { return (*string)(o.Ptr()) }
func nilPhonePtrIn(o collectapi.OptNilIdentifyPhone) *string         { return (*string)(o.Ptr()) }
func nilSubjectIDPtrIn(o collectapi.OptNilIdentifySubjectID) *string { return (*string)(o.Ptr()) }
func timestampPtrIn(o collectapi.OptNilTimestamp) *time.Time {
	return convert.PtrVia(o, func(t collectapi.Timestamp) time.Time { return time.Time(t) })
}

// propertiesIn keeps each number of an Event's properties as the text that was
// sent, so an integer over 2^53 is stored whole.
func propertiesIn(o collectapi.OptNilJSONObject) map[string]any { return convert.NumberMap(o.Or(nil)) }

func traitsIn(o collectapi.OptNilJSONObject) map[string]any { return convert.NumberMap(o.Or(nil)) }

// browserTimeZoneIn and browserLocaleIn are what the browser tells of the visitor, nil when the
// call carries no context.
func browserTimeZoneIn(o collectapi.OptNilCollectIdentifyContext) *string {
	return (*string)(o.Or(collectapi.CollectIdentifyContext{}).TimeZone.Ptr())
}

func browserLocaleIn(o collectapi.OptNilCollectIdentifyContext) *string {
	return (*string)(o.Or(collectapi.CollectIdentifyContext{}).Locale.Ptr())
}
