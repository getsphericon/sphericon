package automations

import (
	"errors"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	errPublicNameRequired = validation.RefuseField(fieldname.PublicName, "automation: add a public name before publishing a version with a send step", i18n.ErrorsAutomationPublicNameRequired)
	errPublicNameLive     = validation.RefuseField(fieldname.PublicName, "automation: a public name is required while the live version has a send step", i18n.ErrorsAutomationPublicNameLive)
)

func normalizePublicName(raw *string) (*string, error) {
	name, err := validation.NameOpt(raw)
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok {
		return nil, refusal.On(fieldname.PublicName)
	}
	return name, err
}
