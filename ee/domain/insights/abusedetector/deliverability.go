package abusedetector

import (
	"time"

	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
)

// DomainRates are the Complaint and Bounce rates of one Sending domain over the window: the
// Bounce rate is undefined while the domain sent fewer than the volume floor, the Complaint rate
// while it made fewer counted deliveries than the complaint floor (the reputation module's, ADR
// 0185). ComplaintCoverage is the share of its deliveries the Complaint rate counts.
type DomainRates struct {
	SendingDomainID   int64
	Domain            string
	Complaint         reputation.Rate
	ComplaintCoverage reputation.Rate
	Bounce            reputation.Rate
}

// Deliverability is a Workspace's rates per Sending domain and its send volume over Window.
type Deliverability struct {
	Window time.Duration
	// VolumeFloor is the fewest sends for the Bounce rate to be defined; ComplaintFloor the fewest
	// counted deliveries for the Complaint rate.
	VolumeFloor    int
	ComplaintFloor int
	// SendVolume is the messages sent in the window across all Sending domains
	// (email.sent Events, by their own timestamp).
	SendVolume int
	Domains    []DomainRates
}
