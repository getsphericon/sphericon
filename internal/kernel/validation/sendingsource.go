package validation

import (
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// ErrSendingSourceInvalid refuses a Sending source that is none of `everything`, `broadcasts`, an
// Automation and a Topic: a text other than `everything`, `broadcasts`, `automation:<id>` and
// `topic:<id>`, a stored kind without its Automation or Topic or with one it does not take, or no
// source where one must be named.
var ErrSendingSourceInvalid = RefuseField(fieldname.SendingSource,
	"consent: sendingSource must be everything, broadcasts, an automation or a topic", i18n.ErrorsSendingSourceInvalid)

// refuseSendingSource turns any error of the sendingsource package into the field's refusal.
func refuseSendingSource(err error) error {
	if err != nil {
		return ErrSendingSourceInvalid
	}
	return nil
}

// SendingSourceOf is sendingsource.Of with its error as ErrSendingSourceInvalid.
func SendingSourceOf(kind sendingsource.Kind, automationID, topicID *int64) (sendingsource.Source, error) {
	src, err := sendingsource.Of(kind, automationID, topicID)
	return src, refuseSendingSource(err)
}

// ParseSendingSource is sendingsource.Parse with its error as ErrSendingSourceInvalid.
func ParseSendingSource(text string) (sendingsource.Source, error) {
	src, err := sendingsource.Parse(text)
	return src, refuseSendingSource(err)
}

// RequireSendingSource is sendingsource.Required with its error as ErrSendingSourceInvalid.
func RequireSendingSource(s sendingsource.Source) error {
	return refuseSendingSource(sendingsource.Required(s))
}
