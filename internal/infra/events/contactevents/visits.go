package contactevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// VisitStarted is a person's visit to the customer's site (GLOSSARY: Visit). It names its person as
// the Event it was read from does: the Visitor of the tracker, or whom an Event source's page names.
type VisitStarted struct {
	events.CollectedEvent
}

func (*VisitStarted) EventName() string { return systemevent.VisitStarted }

func (e *VisitStarted) Project() events.Projection {
	p := e.CollectedEvent.Project()
	p.Action = e.EventName()
	return p
}

// WebhookSample is a sample visit, a test delivery's (events.WebhookSampled).
func (*VisitStarted) WebhookSample(s events.Sample) events.DomainEvent {
	return &VisitStarted{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, VisitorID: "visitor-1", OccurredAt: s.At,
		Properties: map[string]any{
			"url": "https://example.com/pricing", "referrer": "https://news.example.com/",
			"utm_source": "newsletter", "utm_medium": "email", "utm_campaign": "spring",
		},
	}
}
