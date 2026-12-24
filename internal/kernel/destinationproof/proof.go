// Package destinationproof carries verified possession of a Workspace's Destination.
package destinationproof

import "github.com/getsphericon/sphericon/internal/vocabulary/channels"

// Proof is fresh evidence of possession of a particular Destination. The zero value grants
// nothing. Only the Preference and Confirmation link verifiers may create one.
type Proof struct {
	workspaceID int64
	channel     channels.Channel
	destination string
	captured    bool
}

// IssueFreshDestinationProof constructs the evidence after verifying the link and its freshness;
// captured says the message that carried the link was captured, never delivered (ADR 0058).
func IssueFreshDestinationProof(workspaceID int64, channel channels.Channel, destination string, captured bool) Proof {
	return Proof{workspaceID: workspaceID, channel: channel, destination: destination, captured: captured}
}

// Captured reports that the link was read in a Captured message: what it records counts only for a
// send that is captured too.
func (p Proof) Captured() bool { return p.captured }

// Matches reports whether the proof names this exact Workspace, Channel and canonical Destination.
func (p Proof) Matches(workspaceID int64, channel channels.Channel, destination string) bool {
	return p.workspaceID > 0 && p.channel.Valid() && p.destination != "" &&
		p.workspaceID == workspaceID && p.channel == channel && p.destination == destination
}
