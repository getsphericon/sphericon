// Package destinationproof carries verified possession of a Workspace's Destination.
package destinationproof

import "github.com/getsphericon/sphericon/internal/vocabulary/channels"

// Proof is fresh evidence of possession of a particular Destination. The zero value grants
// nothing. Only the Preference and Confirmation link verifiers may create one.
type Proof struct {
	workspaceID int64
	channel     channels.Channel
	destination string
}

// IssueFreshDestinationProof constructs the evidence after verifying the link and its freshness.
func IssueFreshDestinationProof(workspaceID int64, channel channels.Channel, destination string) Proof {
	return Proof{workspaceID: workspaceID, channel: channel, destination: destination}
}

// Matches reports whether the proof names this exact Workspace, Channel and canonical Destination.
func (p Proof) Matches(workspaceID int64, channel channels.Channel, destination string) bool {
	return p.workspaceID > 0 && p.channel.Valid() && p.destination != "" &&
		p.workspaceID == workspaceID && p.channel == channel && p.destination == destination
}
