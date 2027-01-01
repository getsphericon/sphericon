// Package removalcheck is the Removal check (GLOSSARY "Removal check", ADR 0049, ADR 0099): before
// a row is removed, or changed in a way that would break what uses it (a Custom field's type), it
// asks every module that may hold the row whether it does, and refuses with a *liveuse.Error naming
// them. The Workspace's postal address is held the same way by the marketing email still to send
// (ADR 0156), so it is not cleared while that work is live. A Tag and a Custom field are held through Definition use (a Segment's Condition or the version a
// running Contact erasure of it pinned, the live version or the draft of a kept Automation or Rule,
// the Segment version an armed Broadcast or a published Broadcast series pinned), an
// Integration and a Sending domain through Live use (the work that will still send through them, a live
// On-site form's confirmation email included).
//
// It sits at the top of orchestration because the holders are the Segments below it and the
// Broadcasts, Automations and Rules beside it, which the modules of the removed rows (tags,
// contacts, integrations, sendingdomains) know nothing of. It is the one list of their readers,
// which each owner keeps in a subpackage <module>use (segmentsuse, rulesuse, automationsuse,
// broadcastsuse, seriesuse) that easement opens to this package alone (ADR 0110), so a new holder is added
// here and every removal that checks the row sees it. The use cases that remove a checked row
// (tagdeletion, customfieldretyping, integrationdeletion, sendingdomaindeletion, topicarchiving) call it under the
// Workspace lock, which every write that moves a use takes too. Its methods and the readers take
// the scope of that lock, *scoped.WorkspaceLocked (ADR 0108), so none of them runs without it.
package removalcheck

import (
	"context"
	"errors"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments/segmentsuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/automationsuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts/broadcastsuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms/onsiteformsuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules/rulesuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series/seriesuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults/workspaceresultsuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences/adaudiencesuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Module is the Removal check. Every call receives the scope of the transaction the removal runs
// in, under the Workspace's lock (ADR 0099).
type Module struct {
	senders     *messaging.Resolver
	stored      *integrations.Module
	segments    *segmentsuse.Module
	automations *automationsuse.Module
	rules       *rulesuse.Module
	broadcasts  *broadcastsuse.Module
	series      *seriesuse.Module
	forms       *onsiteformsuse.Module
	audiences   *adaudiencesuse.Module
	results     *workspaceresultsuse.Module
}

// New builds the Removal check over the resolver a send builds its sender with: a Sending domain's
// check reads from it the From an Integration sends with, and from the Integrations the From one
// keeps while its account cannot send (fromOf). It builds the readers itself, since easement lets
// no other package import them.
func New(senders *messaging.Resolver, stored *integrations.Module) *Module {
	return &Module{
		senders: senders, stored: stored, segments: segmentsuse.New(), automations: automationsuse.New(), rules: rulesuse.New(),
		broadcasts: broadcastsuse.New(), series: seriesuse.New(), forms: onsiteformsuse.New(),
		audiences: adaudiencesuse.New(), results: workspaceresultsuse.New(),
	}
}

// Tag checks that nothing holds the Tag with the name, in Definition use: a Segment's Condition
// (archived ones too, a leaf or an event test's filter, ADR 0153), a step, the Trigger's filter or a
// Branch's Condition of a kept Automation's live version or draft (ADR 0133, ADR 0124), a kept
// Rule's live version or draft (a Condition leaf or a tag Action), the Condition of the Segment
// version an armed Broadcast pinned, the one a published Broadcast series or On-site form pinned (ADR 0316) and the one an
// Ad audience at work pinned (ADR 0402) and the matcher of a Result of the Results list (ADR 0404). Each names
// the Tag, not its id, so it would
// silently stop matching or applying. It returns nil, or a *liveuse.Error naming them in that order.
func (m *Module) Tag(ctx context.Context, l *scoped.WorkspaceLocked, name string) error {
	segs, err := m.segments.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	erasing, err := m.segments.ErasingWithTag(ctx, l, name)
	if err != nil {
		return err
	}
	autos, err := m.automations.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	kept, err := m.rules.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	armed, err := m.broadcasts.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	series, err := m.series.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	forms, err := m.forms.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	audiences, err := m.audiences.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	results, err := m.results.UsingTag(ctx, l, name)
	if err != nil {
		return err
	}
	return refusal(liveuse.SubjectTag, slices.Concat(liveuse.Segments(segs), liveuse.SegmentErasures(erasing), liveuse.Automations(autos), liveuse.Rules(kept), liveuse.Broadcasts(armed), liveuse.AllBroadcastSeries(series), liveuse.OnsiteForms(forms), liveuse.AdAudiences(audiences), liveuse.WorkspaceResults(results)))
}

// CustomFieldRetype checks that nothing holds the Custom field key against a retype to type t, in
// Definition use: a Segment, a kept Rule and an armed Broadcast that test it with a Condition leaf
// a field of type t does not take, whose Conditions would stop compiling (ADR 0006), or that name
// it in an event test's filter (ADR 0153), a kept Rule that sets it with a Set field, whatever t is
// (ADR 0125), and a kept Automation whose live version's or draft's Set field step sets it, whatever
// t is (ADR 0125), or whose date Trigger or Wait until waits on its date (ADR 0126), whose Trigger filter names it (ADR 0133)
// or whose Branch's Condition tests it with such a leaf or names
// it in an event test's filter (ADR 0124, ADR 0153). A Custom field
// has no delete, so a retype is the change that removes the field a filter names: any retype is
// refused while one does. A leaf every type takes (notNull) does not hold the type. It returns
// nil, or a *liveuse.Error naming them in that order.
func (m *Module) CustomFieldRetype(ctx context.Context, l *scoped.WorkspaceLocked, key string, t customfieldtype.Type) error {
	segs, err := m.segments.UnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	erasing, err := m.segments.ErasingUnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	autos, err := m.automations.UsingCustomField(ctx, l, key, t)
	if err != nil {
		return err
	}
	kept, err := m.rules.UnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	armed, err := m.broadcasts.UnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	series, err := m.series.UnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	forms, err := m.forms.UnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	audiences, err := m.audiences.UnfitForCustomFieldType(ctx, l, key, t)
	if err != nil {
		return err
	}
	results, err := m.results.UsingCustomField(ctx, l, key)
	if err != nil {
		return err
	}
	return refusal(liveuse.SubjectCustomField, slices.Concat(liveuse.Segments(segs), liveuse.SegmentErasures(erasing), liveuse.Automations(autos), liveuse.Rules(kept), liveuse.Broadcasts(armed), liveuse.AllBroadcastSeries(series), liveuse.OnsiteForms(forms), liveuse.AdAudiences(audiences), liveuse.WorkspaceResults(results)))
}

// Topic checks that no Live use sends under the Topic with the id (ADR 0276, ADR 0099): an active
// Automation or Broadcast series that belongs to it, or a scheduled or sending Broadcast. Archiving it
// would put aside a subject people still receive. It returns nil, or a *liveuse.Error naming them,
// Automations first, then Broadcasts, then series.
func (m *Module) Topic(ctx context.Context, l *scoped.WorkspaceLocked, id int64) error {
	autos, err := m.automations.ActiveInTopic(ctx, l, id)
	if err != nil {
		return err
	}
	armed, err := m.broadcasts.ScheduledInTopic(ctx, l, id)
	if err != nil {
		return err
	}
	series, err := m.series.ActiveInTopic(ctx, l, id)
	if err != nil {
		return err
	}
	return refusal(liveuse.SubjectTopic, slices.Concat(liveuse.Automations(autos), liveuse.Broadcasts(armed), liveuse.AllBroadcastSeries(series)))
}

// Integration checks that no Live use sends through the Integration with the id (ADR 0099): a
// scheduled or sending Broadcast, the live version of an active Automation or a version an
// unfinished Enrollment stands on, whose send goes through it by the resolution a send takes
// (integrations.Routes.Through): the Integration it names or, naming none, its own Channel's default. It
// returns nil, or a *liveuse.Error naming that work, Broadcasts first, then Automations, then the active
// Broadcast series, whose next issue goes out the same way.
func (m *Module) Integration(ctx context.Context, l *scoped.WorkspaceLocked, id int64) error {
	sends, err := m.liveSends(ctx, l)
	if err != nil {
		return err
	}
	through := lo.Filter(sends, func(send liveuse.Send, _ int) bool { return send.Uses(id) })
	return refusal(liveuse.SubjectIntegration, liveuse.SendUsers(through))
}

// SendingDomain checks that no Live use sends email from an address on the domain (ADR 0099). A
// domain is used through the domain of a From address, not an id: the From a send's email goes out
// with, its own or, without one, the From of the Integration it goes through (an Automation step
// carries none), by the resolution a send takes (integrations.Routes.Through, messaging.EffectiveFrom). A
// live On-site form uses the domain of the confirmation email its submit sends (ADR 0428). It returns nil,
// or a *liveuse.Error naming that work, Broadcasts first, then Automations, Broadcast series and On-site forms.
func (m *Module) SendingDomain(ctx context.Context, l *scoped.WorkspaceLocked, domain string) error {
	sends, err := m.liveSends(ctx, l)
	if err != nil {
		return err
	}
	fromOfIntegration := map[int64]emailaddress.Address{}
	var onDomain []liveuse.Send
	for _, send := range sends {
		switch send.Channel {
		case channels.Email:
			from := send.From
			if from == "" && send.Integration != nil {
				var known bool
				if from, known = fromOfIntegration[send.Integration.ID]; !known {
					if from, err = m.fromOf(ctx, l.Scope(), send.Integration); err != nil {
						return err
					}
					fromOfIntegration[send.Integration.ID] = from
				}
			}
			if from.Domain() == domain {
				onDomain = append(onDomain, send)
			}
		case channels.SMS, channels.WhatsApp, channels.Telegram: // These sends do not use a sending domain.
		}
	}
	forms, err := m.forms.ConfirmingFrom(ctx, l, domain)
	if err != nil {
		return err
	}
	return refusal(liveuse.SubjectSendingDomain, slices.Concat(liveuse.SendUsers(onDomain), liveuse.OnsiteForms(forms)))
}

// fromOf is the From the Integration sends a message that names none with: the default of the sender
// a send builds (messaging.EffectiveFrom). An account that cannot authorize a send now, paused or
// gone (messaging.ErrNoProvider), builds no sender, yet the Integration's sends go out from the
// address it keeps once the account is back, so that address is its From. A configuration that
// builds no sender (messaging.ErrUnusableConfig) sends nothing until it is saved again, with a From
// of that save: it has none.
func (m *Module) fromOf(ctx context.Context, s *scoped.Scoped, row *ent.Integration) (emailaddress.Address, error) {
	sender, err := m.senders.EmailSender(ctx, s, row)
	if errors.Is(err, messaging.ErrNoProvider) {
		cfg, err := m.stored.Redact(row)
		if err != nil || cfg.Generic == nil {
			return "", err
		}
		return emailaddress.Address(cfg.Generic.Address), nil
	}
	if errors.Is(err, messaging.ErrUnusableConfig) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	from, _ := messaging.EffectiveFrom(sender, "", "")
	return from, nil
}

// PostalAddress checks that no Live use sends marketing email (ADR 0099, ADR 0156), whose footer
// carries the Workspace's postal address: a scheduled or sending email Broadcast, the live version
// of an active Automation with an email send step, or a version with one that an unfinished
// Enrollment stands on, since it still sends through it. Clearing the address would send them
// without one. An active email Broadcast series holds it too. It returns nil, or a *liveuse.Error naming
// that work, Broadcasts first, then Automations, then series.
func (m *Module) PostalAddress(ctx context.Context, l *scoped.WorkspaceLocked) error {
	sends, err := m.liveSends(ctx, l)
	if err != nil {
		return err
	}
	email := lo.Filter(sends, func(send liveuse.Send, _ int) bool { return send.Channel == channels.Email })
	return refusal(liveuse.SubjectPostalAddress, liveuse.SendUsers(email))
}

// liveSends is the Live use that sends (ADR 0099): the Broadcasts' sends, then the
// Automations', then those of the active Broadcast series (ADR 0140).
func (m *Module) liveSends(ctx context.Context, l *scoped.WorkspaceLocked) ([]liveuse.Send, error) {
	sent, err := m.broadcasts.LiveSends(ctx, l)
	if err != nil {
		return nil, err
	}
	stepped, err := m.automations.LiveSends(ctx, l)
	if err != nil {
		return nil, err
	}
	recurring, err := m.series.LiveSends(ctx, l)
	if err != nil {
		return nil, err
	}
	return slices.Concat(sent, stepped, recurring), nil
}

// refusal is the refusal of a removal of the subject the users hold, or nil when none does.
func refusal(what liveuse.Subject, users []liveuse.User) error {
	if len(users) == 0 {
		return nil
	}
	return &liveuse.Error{What: what, Users: users}
}
