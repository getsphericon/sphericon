package automationstep

// VersionStep names a send Step of one version of an Automation (ADR 0122): the version's row id and
// the Step's id, which every version keeps. Step figures, the tracked messages of a Step and the
// revenue credited to its clicks are keyed by it (ADR 0191).
type VersionStep struct {
	VersionID int64 `json:"versionId"`
	StepID    ID    `json:"stepId"`
}

// Sender is the send Step of an Automation's version that sent a message: what the message names,
// and the credit of an Order its click earned (ADR 0191).
type Sender struct {
	VersionStep

	AutomationID int64
}

// Sent is the send Step of a version that sent a message, with the version's number, which the
// contract names a version by: what an Event about the message records, final once it is recorded
// (ADR 0002), as its Automation is recorded beside it.
type Sent struct {
	VersionStep

	Version int `json:"version"`
}
